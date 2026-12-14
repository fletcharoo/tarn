#ifndef TARN_H
#define TARN_H

#include <stdint.h>
#include <string.h>

#include "tarn_generated.h"

typedef uint64_t slot;

typedef struct Str {
	int64_t len;
	char data[];
} Str;

typedef struct Kind {
	int64_t type;
	const Str *name;
	int64_t count;
	const struct Kind *const *params;
	const Str *const *fields;
	const struct Kind *waited;
} Kind;

typedef struct List {
	int64_t len;
	int64_t cap;
	slot *items;
} List;

typedef struct Union {
	int64_t tag;
	slot value;
} Union;

typedef struct ErrorEntry {
	int64_t id;
	const Str *message;
	List *parts;
} ErrorEntry;

typedef struct Map {
	List *keys;
	List *values;
} Map;

typedef struct Frame {
	struct Frame *parent;
	slot registers[];
} Frame;

typedef slot (*BlockFunction)(Frame *parent, slot arg);

typedef struct Closure {
	BlockFunction function;
	Frame *env;
} Closure;

typedef struct Routine {
	Closure *closure;
	slot arg;
	int64_t done;
	slot result;
} Routine;

typedef struct Buffer {
	char *data;
	int64_t len;
	int64_t cap;
} Buffer;

#define STRINGIFY_INNER(x) #x
#define STRINGIFY(x) STRINGIFY_INNER(x)
#define TARN_SYMBOL(name) __asm__(STRINGIFY(__USER_LABEL_PREFIX__) name)

void *tarn_alloc(int64_t size);
_Noreturn void tarn_fault(const char *message);
_Noreturn void tarn_panic(slot message);
_Noreturn void tarn_unreachable(void);
void tarn_write_all(int fd, const char *data, int64_t len);

static inline double slot_to_number(slot value) {
	double number;
	memcpy(&number, &value, sizeof number);
	return number;
}

static inline slot number_to_slot(double number) {
	slot value;
	memcpy(&value, &number, sizeof value);
	return value;
}

int64_t number_to_int(double number);
int64_t index_from_number(double number, int64_t length);

const Str *str_from_bytes(const char *data, int64_t len);
const Str *str_from_cstring(const char *data);
void buffer_append(Buffer *buffer, const char *data, int64_t len);
void buffer_append_str(Buffer *buffer, const Str *str);
const Str *buffer_to_str(Buffer *buffer);

List *list_with_capacity(int64_t capacity);
void list_push(List *list, slot value);

slot tarn_copy(const Kind *kind, slot value);
slot tarn_equal(const Kind *kind, slot left, slot right);
slot tarn_zero(const Kind *kind);
slot tarn_to_str(const Kind *kind, slot value);
slot tarn_call(slot closure, slot arg);
slot tarn_union_new(int64_t tag, const Kind *kind, slot value);
slot tarn_list_new(void);
slot tarn_map_new(void);
slot tarn_error_new(slot message, int64_t id);

const Str *format_number(double number);
double tarn_pow(double base, double exponent);

#endif
