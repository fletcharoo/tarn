#include <errno.h>
#include <math.h>
#include <stdlib.h>
#include <unistd.h>

#include "tarn.h"

slot tarn_entry(void);

static Closure *pending_closure;
static slot pending_arg;

void *tarn_alloc(int64_t size) {
	void *memory = calloc(1, size > 0 ? (size_t)size : 1);
	if (!memory) {
		tarn_fault("out of memory");
	}
	return memory;
}

void tarn_write_all(int fd, const char *data, int64_t len) {
	while (len > 0) {
		ssize_t written = write(fd, data, (size_t)len);
		if (written < 0) {
			if (errno == EINTR) {
				continue;
			}
			return;
		}
		data += written;
		len -= written;
	}
}

static _Noreturn void exit_with_message(const char *prefix, const char *message, int64_t len) {
	tarn_write_all(2, prefix, (int64_t)strlen(prefix));
	tarn_write_all(2, message, len);
	tarn_write_all(2, "\n", 1);
	exit(1);
}

_Noreturn void tarn_fault(const char *message) {
	exit_with_message("error: ", message, (int64_t)strlen(message));
}

_Noreturn void tarn_panic(slot message) {
	const Str *text = (const Str *)message;
	exit_with_message("panic: ", text->data, text->len);
}

_Noreturn void tarn_unreachable(void) {
	tarn_fault(MESSAGE_UNREACHABLE);
}

slot tarn_frame_new(slot parent, int64_t registerCount) {
	Frame *frame = tarn_alloc((int64_t)sizeof(Frame) + registerCount * (int64_t)sizeof(slot));
	frame->parent = (Frame *)parent;
	return (slot)frame;
}

slot tarn_closure_new(slot function, slot env) {
	Closure *closure = tarn_alloc(sizeof(Closure));
	closure->function = (BlockFunction)function;
	closure->env = (Frame *)env;
	return (slot)closure;
}

slot tarn_call(slot closure, slot arg) {
	Closure *current = (Closure *)closure;
	for (;;) {
		if (!current) {
			tarn_fault(MESSAGE_FUNCTION_NOT_SET);
		}
		slot result = current->function(current->env, arg);
		if (!pending_closure) {
			return result;
		}
		current = pending_closure;
		arg = pending_arg;
		pending_closure = NULL;
	}
}

void tarn_tail(slot closure, slot arg) {
	if (!closure) {
		tarn_fault(MESSAGE_FUNCTION_NOT_SET);
	}
	pending_closure = (Closure *)closure;
	pending_arg = arg;
}

static Frame *ancestor(Frame *frame, int64_t depth) {
	for (int64_t i = 0; i < depth; i++) {
		frame = frame->parent;
	}
	return frame;
}

slot tarn_outer_get(slot frame, int64_t depth, int64_t registerIndex, const Kind *kind) {
	return tarn_copy(kind, ancestor((Frame *)frame, depth)->registers[registerIndex]);
}

void tarn_outer_set(slot frame, int64_t depth, int64_t registerIndex, const Kind *kind, slot value) {
	ancestor((Frame *)frame, depth)->registers[registerIndex] = tarn_copy(kind, value);
}

slot tarn_io_write(slot arg) TARN_SYMBOL("tarn.io.write");

static slot write_failed(const char *part) {
	ErrorEntry *entry = tarn_alloc(sizeof(ErrorEntry));
	entry->id = ERROR_IO_WRITE_FAILED_ID;
	entry->message = str_from_cstring(ERROR_IO_WRITE_FAILED_MESSAGE);
	entry->parts = list_with_capacity(1);
	list_push(entry->parts, (slot)str_from_cstring(part));
	List *entries = list_with_capacity(1);
	list_push(entries, (slot)entry);
	Union *result = tarn_alloc(sizeof(Union));
	result->tag = 1;
	result->value = (slot)entries;
	return (slot)result;
}

slot tarn_io_write(slot arg) {
	slot *args = (slot *)arg;
	double fd = slot_to_number(args[0]);
	const Str *data = (const Str *)args[1];

	if (fd != 1 && fd != 2) {
		Buffer part = {0};
		const char *prefix = "invalid file descriptor: ";
		buffer_append(&part, prefix, (int64_t)strlen(prefix));
		buffer_append_str(&part, format_number(fd));
		buffer_append(&part, "", 1);
		return write_failed(part.data);
	}

	const char *remaining = data->data;
	int64_t left = data->len;
	while (left > 0) {
		ssize_t written = write((int)fd, remaining, (size_t)left);
		if (written < 0) {
			if (errno == EINTR) {
				continue;
			}
			return write_failed(strerror(errno));
		}
		remaining += written;
		left -= written;
	}

	Union *result = tarn_alloc(sizeof(Union));
	result->tag = 0;
	result->value = number_to_slot((double)data->len);
	return (slot)result;
}

slot tarn_routine_new(slot closure, slot arg) {
	if (!closure) {
		tarn_fault(MESSAGE_FUNCTION_NOT_SET);
	}
	Routine *routine = tarn_alloc(sizeof(Routine));
	routine->closure = (Closure *)closure;
	routine->arg = arg;
	return (slot)routine;
}

static int same_kind_unordered(const Kind *left, const Kind *right) {
	switch (left->type) {
	case KIND_UNION:
	case KIND_LIST:
	case KIND_MAP:
	case KIND_TUPLE:
	case KIND_ROUTINE:
		if (left->type != right->type || left->count != right->count) {
			return 0;
		}
		break;
	default:
		return left == right;
	}

	if (left->type == KIND_UNION) {
		for (int64_t i = 0; i < left->count; i++) {
			int found = 0;
			for (int64_t j = 0; j < right->count && !found; j++) {
				found = same_kind_unordered(left->params[i], right->params[j]);
			}
			if (!found) {
				return 0;
			}
		}
		return 1;
	}

	for (int64_t i = 0; i < left->count; i++) {
		if (!same_kind_unordered(left->params[i], right->params[i])) {
			return 0;
		}
	}
	return 1;
}

static int64_t unordered_member_index(const Kind *unionKind, const Kind *memberKind) {
	for (int64_t i = 0; i < unionKind->count; i++) {
		if (same_kind_unordered(unionKind->params[i], memberKind)) {
			return i;
		}
	}
	return -1;
}

static slot wait_value(const Kind *waitedKind, const Kind *kind, slot value) {
	switch (kind->type) {
	case KIND_ROUTINE: {
		Routine *routine = (Routine *)value;
		if (!routine->done) {
			routine->result = tarn_call((slot)routine->closure, routine->arg);
			routine->done = 1;
		}
		return tarn_copy(kind->params[0], routine->result);
	}
	case KIND_LIST: {
		List *items = (List *)value;
		List *waited = list_with_capacity(items->len);
		for (int64_t i = 0; i < items->len; i++) {
			list_push(waited, wait_value(waitedKind->params[0], kind->params[0], items->items[i]));
		}
		return (slot)waited;
	}
	case KIND_TUPLE: {
		slot *items = (slot *)value;
		slot *waited = tarn_alloc(kind->count * (int64_t)sizeof(slot));
		for (int64_t i = 0; i < kind->count; i++) {
			waited[i] = wait_value(waitedKind->params[i], kind->params[i], items[i]);
		}
		return (slot)waited;
	}
	case KIND_MAP: {
		Map *source = (Map *)value;
		Map *waited = (Map *)tarn_copy(kind, value);
		for (int64_t i = 0; i < source->values->len; i++) {
			waited->values->items[i] = wait_value(waitedKind->params[1], kind->params[1], source->values->items[i]);
		}
		return (slot)waited;
	}
	case KIND_UNION: {
		Union *source = (Union *)value;
		const Kind *memberKind = kind->params[source->tag];
		if (waitedKind->type != KIND_UNION) {
			return wait_value(waitedKind, memberKind, source->value);
		}

		const Kind *waitedMemberKind = memberKind->waited;
		Union *waited = tarn_alloc(sizeof(Union));
		if (waitedMemberKind->type != KIND_UNION) {
			waited->tag = unordered_member_index(waitedKind, waitedMemberKind);
			waited->value = wait_value(waitedKind->params[waited->tag], memberKind, source->value);
			return (slot)waited;
		}

		Union *inner = (Union *)wait_value(waitedMemberKind, memberKind, source->value);
		waited->tag = unordered_member_index(waitedKind, waitedMemberKind->params[inner->tag]);
		waited->value = inner->value;
		return (slot)waited;
	}
	}
	return value;
}

slot tarn_wait(const Kind *waitedKind, const Kind *kind, slot value) {
	return wait_value(waitedKind, kind, value);
}

int main(void) {
	double result = slot_to_number(tarn_entry());
	if (result != trunc(result) || result < 0 || result > 255) {
		Buffer message = {0};
		const char *prefix = MESSAGE_INVALID_EXIT_CODE ": ";
		buffer_append(&message, prefix, (int64_t)strlen(prefix));
		buffer_append_str(&message, format_number(result));
		exit_with_message("error: ", message.data, message.len);
	}
	return (int)result;
}
