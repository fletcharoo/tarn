#include <errno.h>
#include <fcntl.h>
#include <math.h>
#include <poll.h>
#include <spawn.h>
#include <stdlib.h>
#include <sys/stat.h>
#include <sys/time.h>
#include <sys/wait.h>
#include <unistd.h>

#include "tarn.h"

slot tarn_entry(void);

extern char **environ;

static Closure *pending_closure;
static slot pending_arg;
static int program_argc;
static char **program_argv;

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

static slot extern_error(int64_t id, const char *message, const Str *part) {
	ErrorEntry *entry = tarn_alloc(sizeof(ErrorEntry));
	entry->id = id;
	entry->message = str_from_cstring(message);
	entry->parts = list_with_capacity(1);
	list_push(entry->parts, (slot)part);
	List *entries = list_with_capacity(1);
	list_push(entries, (slot)entry);
	Union *result = tarn_alloc(sizeof(Union));
	result->tag = 1;
	result->value = (slot)entries;
	return (slot)result;
}

static slot write_failed(const char *part) {
	return extern_error(ERROR_IO_WRITE_FAILED_ID, ERROR_IO_WRITE_FAILED_MESSAGE, str_from_cstring(part));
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

slot tarn_file_read(slot arg) TARN_SYMBOL("tarn.file.read");
slot tarn_file_write(slot arg) TARN_SYMBOL("tarn.file.write");
slot tarn_file_append(slot arg) TARN_SYMBOL("tarn.file.append");
slot tarn_file_exists(slot arg) TARN_SYMBOL("tarn.file.exists");
slot tarn_file_delete(slot arg) TARN_SYMBOL("tarn.file.delete");

static slot file_error(int error_number, const Str *path) {
	switch (error_number) {
	case ENOENT:
		return extern_error(ERROR_FILE_NOT_FOUND_ID, ERROR_FILE_NOT_FOUND_MESSAGE, path);
	case EACCES:
	case EPERM:
		return extern_error(ERROR_FILE_PERMISSION_DENIED_ID, ERROR_FILE_PERMISSION_DENIED_MESSAGE, path);
	case EISDIR:
		return extern_error(ERROR_FILE_IS_DIRECTORY_ID, ERROR_FILE_IS_DIRECTORY_MESSAGE, path);
	default:
		return extern_error(ERROR_FILE_FAILED_ID, ERROR_FILE_FAILED_MESSAGE, path);
	}
}

static slot file_success(slot value) {
	Union *result = tarn_alloc(sizeof(Union));
	result->tag = 0;
	result->value = value;
	return (slot)result;
}

static const char *path_to_cstring(const Str *path) {
	if (memchr(path->data, 0, (size_t)path->len)) {
		return NULL;
	}
	char *terminated = tarn_alloc(path->len + 1);
	memcpy(terminated, path->data, (size_t)path->len);
	return terminated;
}

static int open_retrying(const char *path, int flags) {
	int fd;
	do {
		fd = open(path, flags, 0666);
	} while (fd < 0 && errno == EINTR);
	return fd;
}

static int close_failed(int fd) {
	return close(fd) < 0 && errno != EINTR;
}

slot tarn_file_read(slot arg) {
	const Str *path = (const Str *)arg;
	const char *terminated = path_to_cstring(path);
	if (!terminated) {
		return file_error(EINVAL, path);
	}

	int fd = open_retrying(terminated, O_RDONLY);
	if (fd < 0) {
		return file_error(errno, path);
	}

	Buffer contents = {0};
	char chunk[4096];
	for (;;) {
		ssize_t bytes_read = read(fd, chunk, sizeof chunk);
		if (bytes_read < 0) {
			if (errno == EINTR) {
				continue;
			}
			int read_error = errno;
			close(fd);
			return file_error(read_error, path);
		}
		if (bytes_read == 0) {
			break;
		}
		buffer_append(&contents, chunk, (int64_t)bytes_read);
	}

	close(fd);
	return file_success((slot)buffer_to_str(&contents));
}

static slot write_file_with_flags(slot arg, int flags) {
	slot *args = (slot *)arg;
	const Str *path = (const Str *)args[0];
	const Str *data = (const Str *)args[1];
	const char *terminated = path_to_cstring(path);
	if (!terminated) {
		return file_error(EINVAL, path);
	}

	int fd = open_retrying(terminated, flags);
	if (fd < 0) {
		return file_error(errno, path);
	}

	const char *remaining = data->data;
	int64_t left = data->len;
	while (left > 0) {
		ssize_t written = write(fd, remaining, (size_t)left);
		if (written < 0) {
			if (errno == EINTR) {
				continue;
			}
			int write_error = errno;
			close(fd);
			return file_error(write_error, path);
		}
		remaining += written;
		left -= written;
	}

	if (close_failed(fd)) {
		return file_error(errno, path);
	}

	return file_success(number_to_slot((double)data->len));
}

slot tarn_file_write(slot arg) {
	return write_file_with_flags(arg, O_WRONLY | O_CREAT | O_TRUNC);
}

slot tarn_file_append(slot arg) {
	return write_file_with_flags(arg, O_WRONLY | O_CREAT | O_APPEND);
}

slot tarn_file_exists(slot arg) {
	const Str *path = (const Str *)arg;
	const char *terminated = path_to_cstring(path);
	if (!terminated) {
		return file_error(EINVAL, path);
	}

	struct stat info;
	if (stat(terminated, &info) == 0) {
		return file_success(1);
	}
	if (errno == ENOENT) {
		return file_success(0);
	}
	return file_error(errno, path);
}

slot tarn_file_delete(slot arg) {
	const Str *path = (const Str *)arg;
	const char *terminated = path_to_cstring(path);
	if (!terminated) {
		return file_error(EINVAL, path);
	}

	if (unlink(terminated) == 0) {
		return file_success(0);
	}
	int unlink_error = errno;

	if (rmdir(terminated) == 0) {
		return file_success(0);
	}
	int rmdir_error = errno;

	return file_error(rmdir_error != ENOTDIR ? rmdir_error : unlink_error, path);
}

slot tarn_env_args(void) TARN_SYMBOL("tarn.env.args");
slot tarn_env_get(slot arg) TARN_SYMBOL("tarn.env.get");

slot tarn_env_args(void) {
	List *args = list_with_capacity(program_argc > 1 ? program_argc - 1 : 0);
	for (int i = 1; i < program_argc; i++) {
		list_push(args, (slot)str_from_cstring(program_argv[i]));
	}
	return (slot)args;
}

slot tarn_env_get(slot arg) {
	const Str *name = (const Str *)arg;
	const char *terminated = path_to_cstring(name);
	Union *result = tarn_alloc(sizeof(Union));
	result->tag = 1;
	if (!terminated || name->len == 0 || memchr(name->data, '=', (size_t)name->len)) {
		return (slot)result;
	}

	const char *value = getenv(terminated);
	if (value) {
		result->tag = 0;
		result->value = (slot)str_from_cstring(value);
	}
	return (slot)result;
}

slot tarn_process_run(slot arg) TARN_SYMBOL("tarn.process.run");
slot tarn_time_unix_micro(void) TARN_SYMBOL("tarn.time.unix_micro");

static slot process_start_failed(const Str *command) {
	return extern_error(ERROR_PROCESS_START_FAILED_ID, ERROR_PROCESS_START_FAILED_MESSAGE, command);
}

static void read_available(int *fd, Buffer *output) {
	char chunk[4096];
	ssize_t bytes_read = read(*fd, chunk, sizeof chunk);
	if (bytes_read > 0) {
		buffer_append(output, chunk, (int64_t)bytes_read);
		return;
	}
	if (bytes_read < 0 && errno == EINTR) {
		return;
	}
	close(*fd);
	*fd = -1;
}

slot tarn_process_run(slot arg) {
	slot *args = (slot *)arg;
	const Str *command = (const Str *)args[0];
	const List *commandArgs = (const List *)args[1];

	char **argv = tarn_alloc((commandArgs->len + 2) * (int64_t)sizeof(char *));
	argv[0] = (char *)path_to_cstring(command);
	if (!argv[0]) {
		return process_start_failed(command);
	}
	for (int64_t i = 0; i < commandArgs->len; i++) {
		argv[i + 1] = (char *)path_to_cstring((const Str *)commandArgs->items[i]);
		if (!argv[i + 1]) {
			return process_start_failed(command);
		}
	}

	int stdout_pipe[2];
	int stderr_pipe[2];
	if (pipe(stdout_pipe) < 0) {
		return process_start_failed(command);
	}
	if (pipe(stderr_pipe) < 0) {
		close(stdout_pipe[0]);
		close(stdout_pipe[1]);
		return process_start_failed(command);
	}

	posix_spawn_file_actions_t actions;
	posix_spawn_file_actions_init(&actions);
	posix_spawn_file_actions_addopen(&actions, 0, "/dev/null", O_RDONLY, 0);
	posix_spawn_file_actions_adddup2(&actions, stdout_pipe[1], 1);
	posix_spawn_file_actions_adddup2(&actions, stderr_pipe[1], 2);
	posix_spawn_file_actions_addclose(&actions, stdout_pipe[0]);
	posix_spawn_file_actions_addclose(&actions, stderr_pipe[0]);
	posix_spawn_file_actions_addclose(&actions, stdout_pipe[1]);
	posix_spawn_file_actions_addclose(&actions, stderr_pipe[1]);

	pid_t pid;
	int spawn_error = posix_spawnp(&pid, argv[0], &actions, NULL, argv, environ);
	posix_spawn_file_actions_destroy(&actions);
	close(stdout_pipe[1]);
	close(stderr_pipe[1]);

	if (spawn_error) {
		close(stdout_pipe[0]);
		close(stderr_pipe[0]);
		if (spawn_error == ENOENT) {
			return extern_error(ERROR_PROCESS_NOT_FOUND_ID, ERROR_PROCESS_NOT_FOUND_MESSAGE, command);
		}
		return process_start_failed(command);
	}

	Buffer output = {0};
	Buffer error_output = {0};
	struct pollfd fds[2] = {{.fd = stdout_pipe[0], .events = POLLIN}, {.fd = stderr_pipe[0], .events = POLLIN}};
	while (fds[0].fd >= 0 || fds[1].fd >= 0) {
		if (poll(fds, 2, -1) < 0) {
			if (errno == EINTR) {
				continue;
			}
			break;
		}
		if (fds[0].fd >= 0 && fds[0].revents) {
			read_available(&fds[0].fd, &output);
		}
		if (fds[1].fd >= 0 && fds[1].revents) {
			read_available(&fds[1].fd, &error_output);
		}
	}
	for (int i = 0; i < 2; i++) {
		if (fds[i].fd >= 0) {
			close(fds[i].fd);
		}
	}

	int status;
	pid_t waited;
	do {
		waited = waitpid(pid, &status, 0);
	} while (waited < 0 && errno == EINTR);

	if (waited < 0 || !WIFEXITED(status) || WEXITSTATUS(status) != 0) {
		return extern_error(ERROR_PROCESS_FAILED_ID, ERROR_PROCESS_FAILED_MESSAGE, buffer_to_str(&error_output));
	}
	return file_success((slot)buffer_to_str(&output));
}

slot tarn_time_unix_micro(void) {
	struct timeval now;
	gettimeofday(&now, NULL);
	return number_to_slot((double)now.tv_sec * 1000000.0 + (double)now.tv_usec);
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

int main(int argc, char **argv) {
	program_argc = argc;
	program_argv = argv;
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
