#include <math.h>
#include <stdlib.h>

#include "tarn.h"

static const Str empty_str = {0};

int64_t number_to_int(double number) {
	if (!(number > -9223372036854775808.0 && number < 9223372036854775808.0)) {
		return INT64_MIN;
	}
	return (int64_t)number;
}

int64_t index_from_number(double number, int64_t length) {
	int64_t index = number_to_int(number);
	if (index < 0 || index >= length) {
		tarn_fault(MESSAGE_INDEX_OUT_OF_RANGE);
	}
	return index;
}

static void check_slice_bounds(int64_t from, int64_t to, int64_t length) {
	if (from < 0 || from > to + 1 || to >= length) {
		tarn_panic((slot)str_from_cstring(MESSAGE_SLICE_OUT_OF_RANGE));
	}
}

const Str *str_from_bytes(const char *data, int64_t len) {
	Str *str = tarn_alloc((int64_t)sizeof(Str) + len + 1);
	str->len = len;
	if (len > 0) {
		memcpy(str->data, data, (size_t)len);
	}
	return str;
}

const Str *str_from_cstring(const char *data) {
	return str_from_bytes(data, (int64_t)strlen(data));
}

void buffer_append(Buffer *buffer, const char *data, int64_t len) {
	if (buffer->len + len > buffer->cap) {
		int64_t capacity = buffer->cap * 2 + 16;
		while (capacity < buffer->len + len) {
			capacity *= 2;
		}
		char *grown = tarn_alloc(capacity);
		if (buffer->len > 0) {
			memcpy(grown, buffer->data, (size_t)buffer->len);
		}
		buffer->data = grown;
		buffer->cap = capacity;
	}
	if (len > 0) {
		memcpy(buffer->data + buffer->len, data, (size_t)len);
	}
	buffer->len += len;
}

static void buffer_append_cstring(Buffer *buffer, const char *data) {
	buffer_append(buffer, data, (int64_t)strlen(data));
}

void buffer_append_str(Buffer *buffer, const Str *str) {
	buffer_append(buffer, str->data, str->len);
}

const Str *buffer_to_str(Buffer *buffer) {
	return str_from_bytes(buffer->data, buffer->len);
}

static int32_t decode_rune(const unsigned char *data, int64_t len, int64_t *size) {
	unsigned char first = data[0];
	*size = 1;
	if (first < 0x80) {
		return first;
	}

	int64_t width;
	unsigned char low = 0x80, high = 0xBF;
	if (first >= 0xC2 && first <= 0xDF) {
		width = 2;
	} else if (first >= 0xE0 && first <= 0xEF) {
		width = 3;
		if (first == 0xE0) {
			low = 0xA0;
		} else if (first == 0xED) {
			high = 0x9F;
		}
	} else if (first >= 0xF0 && first <= 0xF4) {
		width = 4;
		if (first == 0xF0) {
			low = 0x90;
		} else if (first == 0xF4) {
			high = 0x8F;
		}
	} else {
		return 0xFFFD;
	}

	if (len < width || data[1] < low || data[1] > high) {
		return 0xFFFD;
	}
	for (int64_t i = 2; i < width; i++) {
		if (data[i] < 0x80 || data[i] > 0xBF) {
			return 0xFFFD;
		}
	}

	*size = width;
	if (width == 2) {
		return ((first & 0x1F) << 6) | (data[1] & 0x3F);
	}
	if (width == 3) {
		return ((first & 0x0F) << 12) | ((data[1] & 0x3F) << 6) | (data[2] & 0x3F);
	}
	return ((first & 0x07) << 18) | ((data[1] & 0x3F) << 12) | ((data[2] & 0x3F) << 6) | (data[3] & 0x3F);
}

static void buffer_append_rune(Buffer *buffer, int32_t rune) {
	char encoded[4];
	int64_t len;
	if (rune < 0x80) {
		encoded[0] = (char)rune;
		len = 1;
	} else if (rune < 0x800) {
		encoded[0] = (char)(0xC0 | (rune >> 6));
		encoded[1] = (char)(0x80 | (rune & 0x3F));
		len = 2;
	} else if (rune < 0x10000) {
		encoded[0] = (char)(0xE0 | (rune >> 12));
		encoded[1] = (char)(0x80 | ((rune >> 6) & 0x3F));
		encoded[2] = (char)(0x80 | (rune & 0x3F));
		len = 3;
	} else {
		encoded[0] = (char)(0xF0 | (rune >> 18));
		encoded[1] = (char)(0x80 | ((rune >> 12) & 0x3F));
		encoded[2] = (char)(0x80 | ((rune >> 6) & 0x3F));
		encoded[3] = (char)(0x80 | (rune & 0x3F));
		len = 4;
	}
	buffer_append(buffer, encoded, len);
}

static int32_t *str_to_runes(const Str *str, int64_t *count) {
	int32_t *runes = tarn_alloc((str->len + 1) * (int64_t)sizeof(int32_t));
	int64_t offset = 0;
	*count = 0;
	while (offset < str->len) {
		int64_t size;
		runes[(*count)++] = decode_rune((const unsigned char *)str->data + offset, str->len - offset, &size);
		offset += size;
	}
	return runes;
}

static const Str *runes_to_str(const int32_t *runes, int64_t from, int64_t to) {
	Buffer buffer = {0};
	for (int64_t i = from; i < to; i++) {
		buffer_append_rune(&buffer, runes[i]);
	}
	return buffer_to_str(&buffer);
}

slot tarn_concat(slot left, slot right) {
	Buffer buffer = {0};
	buffer_append_str(&buffer, (const Str *)left);
	buffer_append_str(&buffer, (const Str *)right);
	return (slot)buffer_to_str(&buffer);
}

double tarn_str_len(slot source) {
	int64_t count;
	str_to_runes((const Str *)source, &count);
	return (double)count;
}

slot tarn_str_get(slot source, double index) {
	int64_t count;
	int32_t *runes = str_to_runes((const Str *)source, &count);
	int64_t position = index_from_number(index, count);
	return (slot)runes_to_str(runes, position, position + 1);
}

slot tarn_str_set(slot target, double index, slot value) {
	int64_t valueCount;
	int32_t *valueRunes = str_to_runes((const Str *)value, &valueCount);
	if (valueCount != 1) {
		tarn_panic((slot)str_from_cstring(MESSAGE_STR_SET_NOT_ONE_CODE_POINT));
	}

	int64_t count;
	int32_t *runes = str_to_runes((const Str *)target, &count);
	runes[index_from_number(index, count)] = valueRunes[0];
	return (slot)runes_to_str(runes, 0, count);
}

slot tarn_str_slice(slot target, double from, double to) {
	int64_t count;
	int32_t *runes = str_to_runes((const Str *)target, &count);
	int64_t start = number_to_int(from), end = number_to_int(to);
	check_slice_bounds(start, end, count);
	return (slot)runes_to_str(runes, start, end + 1);
}

List *list_with_capacity(int64_t capacity) {
	List *list = tarn_alloc(sizeof(List));
	list->cap = capacity;
	list->items = tarn_alloc(capacity * (int64_t)sizeof(slot));
	return list;
}

void list_push(List *list, slot value) {
	if (list->len == list->cap) {
		int64_t capacity = list->cap * 2 + 4;
		slot *grown = tarn_alloc(capacity * (int64_t)sizeof(slot));
		if (list->len > 0) {
			memcpy(grown, list->items, (size_t)list->len * sizeof(slot));
		}
		list->items = grown;
		list->cap = capacity;
	}
	list->items[list->len++] = value;
}

static int64_t list_length(slot list) {
	return list ? ((List *)list)->len : 0;
}

slot tarn_list_new(void) {
	return (slot)list_with_capacity(0);
}

slot tarn_list_add(slot list, slot value) {
	if (!list) {
		list = tarn_list_new();
	}
	list_push((List *)list, value);
	return list;
}

void tarn_list_set(slot list, double index, slot value) {
	List *target = (List *)list;
	target->items[index_from_number(index, list_length(list))] = value;
}

slot tarn_list_get(slot list, double index) {
	return ((List *)list)->items[index_from_number(index, list_length(list))];
}

slot tarn_list_del(slot list, double index) {
	List *target = (List *)list;
	int64_t position = index_from_number(index, list_length(list));
	memmove(target->items + position, target->items + position + 1, (size_t)(target->len - position - 1) * sizeof(slot));
	target->len--;
	return list;
}

slot tarn_list_slice(slot list, double from, double to) {
	int64_t start = number_to_int(from), end = number_to_int(to);
	check_slice_bounds(start, end, list_length(list));
	List *source = (List *)list;
	List *sliced = list_with_capacity(end - start + 1);
	for (int64_t i = start; i <= end; i++) {
		list_push(sliced, source->items[i]);
	}
	return (slot)sliced;
}

double tarn_list_len(slot list) {
	return (double)list_length(list);
}

void tarn_tuple_set(slot tuple, double index, slot value) {
	((slot *)tuple)[number_to_int(index)] = value;
}

slot tarn_tuple_get(slot tuple, double index) {
	return ((slot *)tuple)[number_to_int(index)];
}

void tarn_record_set(slot record, int64_t field, const Kind *kind, slot value) {
	((slot *)record)[field] = tarn_copy(kind, value);
}

slot tarn_record_get(slot record, int64_t field, const Kind *kind) {
	return tarn_copy(kind, ((slot *)record)[field]);
}

slot tarn_union_new(int64_t tag, const Kind *kind, slot value) {
	Union *created = tarn_alloc(sizeof(Union));
	created->tag = tag;
	created->value = tarn_copy(kind, value);
	return (slot)created;
}

slot tarn_union_get(slot value, int64_t tag, const Kind *kind) {
	Union *source = (Union *)value;
	if (source->tag != tag) {
		tarn_fault(MESSAGE_UNION_WRONG_MEMBER);
	}
	return tarn_copy(kind, source->value);
}

slot tarn_union_is(slot value, int64_t tag) {
	return ((Union *)value)->tag == tag;
}

static ErrorEntry *error_entry_new(int64_t id, const Str *message, List *parts) {
	ErrorEntry *entry = tarn_alloc(sizeof(ErrorEntry));
	entry->id = id;
	entry->message = message;
	entry->parts = parts;
	return entry;
}

slot tarn_error_new(slot message, int64_t id) {
	List *entries = list_with_capacity(1);
	list_push(entries, (slot)error_entry_new(id, (const Str *)message, list_with_capacity(0)));
	return (slot)entries;
}

slot tarn_error_get(slot error, double index) {
	List *entries = list_with_capacity(1);
	list_push(entries, tarn_list_get(error, index));
	return (slot)entries;
}

static List *list_shallow_copy(slot list) {
	List *copied = list_with_capacity(list_length(list));
	for (int64_t i = 0; i < list_length(list); i++) {
		list_push(copied, ((List *)list)->items[i]);
	}
	return copied;
}

slot tarn_error_concat_string(slot error, slot part) {
	List *entries = list_shallow_copy(error);
	ErrorEntry *last = (ErrorEntry *)entries->items[entries->len - 1];
	List *parts = list_shallow_copy((slot)last->parts);
	list_push(parts, part);
	entries->items[entries->len - 1] = (slot)error_entry_new(last->id, last->message, parts);
	return (slot)entries;
}

slot tarn_error_concat_error(slot error, slot other) {
	List *entries = list_shallow_copy(error);
	for (int64_t i = 0; i < list_length(other); i++) {
		list_push(entries, ((List *)other)->items[i]);
	}
	return (slot)entries;
}

slot tarn_error_is(slot left, slot right) {
	for (int64_t i = 0; i < list_length(left); i++) {
		for (int64_t j = 0; j < list_length(right); j++) {
			if (((ErrorEntry *)((List *)left)->items[i])->id == ((ErrorEntry *)((List *)right)->items[j])->id) {
				return 1;
			}
		}
	}
	return 0;
}

static Map *map_new(void) {
	Map *map = tarn_alloc(sizeof(Map));
	map->keys = list_with_capacity(0);
	map->values = list_with_capacity(0);
	return map;
}

slot tarn_map_new(void) {
	return (slot)map_new();
}

static int64_t map_find(Map *map, const Kind *keyKind, slot key) {
	for (int64_t i = 0; i < map->keys->len; i++) {
		if (tarn_equal(keyKind, map->keys->items[i], key)) {
			return i;
		}
	}
	return -1;
}

static int contains_nan(const Kind *kind, slot value) {
	switch (kind->type) {
	case KIND_NUMBER:
		return isnan(slot_to_number(value));
	case KIND_LIST:
		for (int64_t i = 0; i < list_length(value); i++) {
			if (contains_nan(kind->params[0], ((List *)value)->items[i])) {
				return 1;
			}
		}
		return 0;
	case KIND_TUPLE:
	case KIND_RECORD:
		for (int64_t i = 0; i < kind->count; i++) {
			if (contains_nan(kind->params[i], ((slot *)value)[i])) {
				return 1;
			}
		}
		return 0;
	case KIND_UNION:
		return contains_nan(kind->params[((Union *)value)->tag], ((Union *)value)->value);
	}
	return 0;
}

void tarn_map_set(slot map, const Kind *keyKind, slot key, slot value) {
	if (contains_nan(keyKind, key)) {
		tarn_panic((slot)str_from_cstring(MESSAGE_MAP_KEY_NAN));
	}

	Map *target = (Map *)map;
	int64_t index = map_find(target, keyKind, key);
	if (index != -1) {
		target->values->items[index] = value;
		return;
	}
	list_push(target->keys, key);
	list_push(target->values, value);
}

slot tarn_map_has(slot map, const Kind *keyKind, slot key) {
	return map_find((Map *)map, keyKind, key) != -1;
}

slot tarn_map_get(slot map, const Kind *keyKind, slot key) {
	Map *source = (Map *)map;
	int64_t index = map_find(source, keyKind, key);
	if (index == -1) {
		tarn_panic((slot)str_from_cstring(MESSAGE_MAP_KEY_NOT_FOUND));
	}
	return source->values->items[index];
}

slot tarn_map_key_at(slot map, double index) {
	return tarn_list_get((slot)((Map *)map)->keys, index);
}

slot tarn_map_value_at(slot map, double index) {
	return tarn_list_get((slot)((Map *)map)->values, index);
}

double tarn_map_len(slot map) {
	return (double)((Map *)map)->keys->len;
}

slot tarn_copy(const Kind *kind, slot value) {
	if (!value) {
		return value;
	}

	switch (kind->type) {
	case KIND_LIST: {
		List *copied = list_with_capacity(list_length(value));
		for (int64_t i = 0; i < list_length(value); i++) {
			list_push(copied, tarn_copy(kind->params[0], ((List *)value)->items[i]));
		}
		return (slot)copied;
	}
	case KIND_ERROR:
		return (slot)list_shallow_copy(value);
	case KIND_TUPLE:
	case KIND_RECORD: {
		slot *copied = tarn_alloc(kind->count * (int64_t)sizeof(slot));
		for (int64_t i = 0; i < kind->count; i++) {
			copied[i] = tarn_copy(kind->params[i], ((slot *)value)[i]);
		}
		return (slot)copied;
	}
	case KIND_UNION: {
		Union *source = (Union *)value;
		return tarn_union_new(source->tag, kind->params[source->tag], source->value);
	}
	case KIND_MAP: {
		Map *source = (Map *)value;
		Map *copied = tarn_alloc(sizeof(Map));
		copied->keys = (List *)tarn_copy(&(Kind){.type = KIND_LIST, .count = 1, .params = &kind->params[0]}, (slot)source->keys);
		copied->values = (List *)tarn_copy(&(Kind){.type = KIND_LIST, .count = 1, .params = &kind->params[1]}, (slot)source->values);
		return (slot)copied;
	}
	}
	return value;
}

static int str_equal(const Str *left, const Str *right) {
	return left->len == right->len && memcmp(left->data, right->data, (size_t)left->len) == 0;
}

slot tarn_equal(const Kind *kind, slot left, slot right) {
	switch (kind->type) {
	case KIND_NUMBER:
		return slot_to_number(left) == slot_to_number(right);
	case KIND_STRING:
		return str_equal((const Str *)left, (const Str *)right);
	case KIND_LIST:
		if (list_length(left) != list_length(right)) {
			return 0;
		}
		for (int64_t i = 0; i < list_length(left); i++) {
			if (!tarn_equal(kind->params[0], ((List *)left)->items[i], ((List *)right)->items[i])) {
				return 0;
			}
		}
		return 1;
	case KIND_ERROR:
		if (list_length(left) != list_length(right)) {
			return 0;
		}
		for (int64_t i = 0; i < list_length(left); i++) {
			ErrorEntry *leftEntry = (ErrorEntry *)((List *)left)->items[i];
			ErrorEntry *rightEntry = (ErrorEntry *)((List *)right)->items[i];
			if (leftEntry->id != rightEntry->id || !str_equal(leftEntry->message, rightEntry->message) ||
			    leftEntry->parts->len != rightEntry->parts->len) {
				return 0;
			}
			for (int64_t j = 0; j < leftEntry->parts->len; j++) {
				if (!str_equal((const Str *)leftEntry->parts->items[j], (const Str *)rightEntry->parts->items[j])) {
					return 0;
				}
			}
		}
		return 1;
	case KIND_TUPLE:
	case KIND_RECORD:
		for (int64_t i = 0; i < kind->count; i++) {
			if (!tarn_equal(kind->params[i], ((slot *)left)[i], ((slot *)right)[i])) {
				return 0;
			}
		}
		return 1;
	case KIND_UNION: {
		Union *leftUnion = (Union *)left, *rightUnion = (Union *)right;
		return leftUnion->tag == rightUnion->tag && tarn_equal(kind->params[leftUnion->tag], leftUnion->value, rightUnion->value);
	}
	case KIND_MAP: {
		Map *leftMap = (Map *)left, *rightMap = (Map *)right;
		if (leftMap->keys->len != rightMap->keys->len) {
			return 0;
		}
		for (int64_t i = 0; i < leftMap->keys->len; i++) {
			int64_t index = map_find(rightMap, kind->params[0], leftMap->keys->items[i]);
			if (index == -1 || !tarn_equal(kind->params[1], leftMap->values->items[i], rightMap->values->items[index])) {
				return 0;
			}
		}
		return 1;
	}
	case KIND_FUNCTION: {
		if (left == right) {
			return 1;
		}
		if (!left || !right) {
			return 0;
		}
		Closure *leftClosure = (Closure *)left, *rightClosure = (Closure *)right;
		return leftClosure->function == rightClosure->function && leftClosure->env == rightClosure->env;
	}
	}
	return left == right;
}

typedef struct Building {
	const Kind *kind;
	const struct Building *next;
} Building;

static int is_building(const Building *building, const Kind *kind) {
	for (; building; building = building->next) {
		if (building->kind == kind) {
			return 1;
		}
	}
	return 0;
}

static int is_inhabited(const Kind *kind, const Building *building) {
	switch (kind->type) {
	case KIND_TUPLE:
	case KIND_RECORD: {
		Building current = {kind, building};
		if (kind->type == KIND_RECORD) {
			if (is_building(building, kind)) {
				return 0;
			}
			building = &current;
		}
		for (int64_t i = 0; i < kind->count; i++) {
			if (!is_inhabited(kind->params[i], building)) {
				return 0;
			}
		}
		return 1;
	}
	case KIND_UNION:
		for (int64_t i = 0; i < kind->count; i++) {
			if (is_inhabited(kind->params[i], building)) {
				return 1;
			}
		}
		return 0;
	}
	return 1;
}

static slot zero_value(const Kind *kind, const Building *building) {
	switch (kind->type) {
	case KIND_STRING:
		return (slot)&empty_str;
	case KIND_LIST:
	case KIND_ERROR:
		return tarn_list_new();
	case KIND_TUPLE:
	case KIND_RECORD: {
		Building current = {kind, building};
		if (kind->type == KIND_RECORD) {
			building = &current;
		}
		slot *fields = tarn_alloc(kind->count * (int64_t)sizeof(slot));
		for (int64_t i = 0; i < kind->count; i++) {
			fields[i] = zero_value(kind->params[i], building);
		}
		return (slot)fields;
	}
	case KIND_UNION:
		for (int64_t i = 0; i < kind->count; i++) {
			if (is_inhabited(kind->params[i], building)) {
				Union *created = tarn_alloc(sizeof(Union));
				created->tag = i;
				created->value = zero_value(kind->params[i], building);
				return (slot)created;
			}
		}
		return 0;
	case KIND_MAP:
		return tarn_map_new();
	}
	return 0;
}

slot tarn_zero(const Kind *kind) {
	return zero_value(kind, NULL);
}

static void append_escaped(Buffer *buffer, const Str *str) {
	buffer_append_cstring(buffer, "\"");
	for (int64_t i = 0; i < str->len; i++) {
		switch (str->data[i]) {
		case '\\':
			buffer_append_cstring(buffer, "\\\\");
			break;
		case '"':
			buffer_append_cstring(buffer, "\\\"");
			break;
		case '\n':
			buffer_append_cstring(buffer, "\\n");
			break;
		case '\r':
			buffer_append_cstring(buffer, "\\r");
			break;
		case '\t':
			buffer_append_cstring(buffer, "\\t");
			break;
		case '%':
			if (i + 1 < str->len && str->data[i + 1] == '(') {
				buffer_append_cstring(buffer, "\\");
			}
			buffer_append_cstring(buffer, "%");
			break;
		default:
			buffer_append(buffer, &str->data[i], 1);
		}
	}
	buffer_append_cstring(buffer, "\"");
}

static void format_value(Buffer *buffer, const Kind *kind, slot value, int nested) {
	switch (kind->type) {
	case KIND_STRING:
		if (nested) {
			append_escaped(buffer, (const Str *)value);
		} else {
			buffer_append_str(buffer, (const Str *)value);
		}
		return;
	case KIND_NUMBER:
		buffer_append_str(buffer, format_number(slot_to_number(value)));
		return;
	case KIND_BOOL:
		buffer_append_cstring(buffer, value ? "true" : "false");
		return;
	case KIND_LIST:
		buffer_append_cstring(buffer, "{");
		for (int64_t i = 0; i < list_length(value); i++) {
			if (i > 0) {
				buffer_append_cstring(buffer, ", ");
			}
			format_value(buffer, kind->params[0], ((List *)value)->items[i], 1);
		}
		buffer_append_cstring(buffer, "}");
		return;
	case KIND_TUPLE:
		buffer_append_cstring(buffer, "(");
		for (int64_t i = 0; i < kind->count; i++) {
			if (i > 0) {
				buffer_append_cstring(buffer, ", ");
			}
			format_value(buffer, kind->params[i], ((slot *)value)[i], 1);
		}
		buffer_append_cstring(buffer, ")");
		return;
	case KIND_RECORD:
		buffer_append_str(buffer, kind->name);
		buffer_append_cstring(buffer, "{");
		for (int64_t i = 0; i < kind->count; i++) {
			if (i > 0) {
				buffer_append_cstring(buffer, ", ");
			}
			buffer_append_str(buffer, kind->fields[i]);
			buffer_append_cstring(buffer, "=");
			format_value(buffer, kind->params[i], ((slot *)value)[i], 1);
		}
		buffer_append_cstring(buffer, "}");
		return;
	case KIND_UNION: {
		Union *source = (Union *)value;
		format_value(buffer, kind->params[source->tag], source->value, nested);
		return;
	}
	case KIND_ENUM:
		buffer_append_str(buffer, kind->name);
		buffer_append_cstring(buffer, ".");
		buffer_append_str(buffer, kind->fields[value]);
		return;
	case KIND_NONE:
		buffer_append_cstring(buffer, "none");
		return;
	case KIND_FUNCTION:
		buffer_append_cstring(buffer, "function");
		return;
	case KIND_MAP: {
		Map *source = (Map *)value;
		buffer_append_cstring(buffer, "{");
		for (int64_t i = 0; i < source->keys->len; i++) {
			if (i > 0) {
				buffer_append_cstring(buffer, ", ");
			}
			format_value(buffer, kind->params[0], source->keys->items[i], 1);
			buffer_append_cstring(buffer, " = ");
			format_value(buffer, kind->params[1], source->values->items[i], 1);
		}
		buffer_append_cstring(buffer, "}");
		return;
	}
	case KIND_ERROR:
		for (int64_t i = 0; i < list_length(value); i++) {
			ErrorEntry *entry = (ErrorEntry *)((List *)value)->items[i];
			if (i > 0) {
				buffer_append_cstring(buffer, "; ");
			}
			buffer_append_str(buffer, entry->message);
			for (int64_t j = 0; j < entry->parts->len; j++) {
				buffer_append_cstring(buffer, j == 0 ? ": " : ", ");
				buffer_append_str(buffer, (const Str *)entry->parts->items[j]);
			}
		}
		return;
	}
}

slot tarn_to_str(const Kind *kind, slot value) {
	Buffer buffer = {0};
	format_value(&buffer, kind, value, 0);
	return (slot)buffer_to_str(&buffer);
}
