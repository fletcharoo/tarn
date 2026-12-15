#include <math.h>
#include <stdio.h>
#include <stdlib.h>

#include "tarn.h"

double tarn_rem(double dividend, double divisor) {
	return fmod(dividend, divisor);
}

double tarn_mod(double dividend, double divisor) {
	double remainder = fmod(dividend, divisor);
	if (remainder != 0 && (remainder < 0) != (divisor < 0)) {
		remainder += divisor;
	}
	if (remainder == 0) {
		return copysign(0, divisor);
	}
	return remainder;
}

double tarn_idiv(double dividend, double divisor) {
	return floor(dividend / divisor);
}

const Str *format_number(double number) {
	if (isnan(number)) {
		return str_from_cstring("nan");
	}
	if (isinf(number)) {
		return str_from_cstring(number > 0 ? "inf" : "-inf");
	}

	char scientific[64];
	for (int precision = 1; precision <= 17; precision++) {
		snprintf(scientific, sizeof scientific, "%.*e", precision - 1, number);
		if (strtod(scientific, NULL) == number) {
			break;
		}
	}

	const char *cursor = scientific;
	int negative = *cursor == '-';
	if (negative) {
		cursor++;
	}

	char digits[32];
	int digitCount = 0;
	for (; *cursor != 'e'; cursor++) {
		if (*cursor != '.') {
			digits[digitCount++] = *cursor;
		}
	}
	int exponent = atoi(cursor + 1);
	while (digitCount > 1 && digits[digitCount - 1] == '0') {
		digitCount--;
	}

	Buffer buffer = {0};
	if (negative) {
		buffer_append(&buffer, "-", 1);
	}
	int point = exponent + 1;
	if (point <= 0) {
		buffer_append(&buffer, "0.", 2);
		for (int i = 0; i < -point; i++) {
			buffer_append(&buffer, "0", 1);
		}
		buffer_append(&buffer, digits, digitCount);
	} else if (point >= digitCount) {
		buffer_append(&buffer, digits, digitCount);
		for (int i = digitCount; i < point; i++) {
			buffer_append(&buffer, "0", 1);
		}
	} else {
		buffer_append(&buffer, digits, point);
		buffer_append(&buffer, ".", 1);
		buffer_append(&buffer, digits + point, digitCount - point);
	}
	return buffer_to_str(&buffer);
}

static int is_literal(const Str *text, const char *literal) {
	return text->len == (int64_t)strlen(literal) && memcmp(text->data, literal, (size_t)text->len) == 0;
}

static int is_digit(char c) {
	return c >= '0' && c <= '9';
}

static int is_number_text(const Str *text) {
	if (is_literal(text, "nan") || is_literal(text, "inf") || is_literal(text, "-inf")) {
		return 1;
	}

	int64_t i = 0;
	if (i < text->len && text->data[i] == '-') {
		i++;
	}
	int64_t integerStart = i;
	while (i < text->len && is_digit(text->data[i])) {
		i++;
	}
	if (i == integerStart) {
		return 0;
	}
	if (i < text->len && text->data[i] == '.') {
		i++;
		int64_t fractionStart = i;
		while (i < text->len && is_digit(text->data[i])) {
			i++;
		}
		if (i == fractionStart) {
			return 0;
		}
	}
	return i == text->len;
}

slot tarn_to_num(slot source, int64_t numberTag, int64_t errorTag, int64_t errorID) {
	const Str *text = (const Str *)source;
	if (is_number_text(text)) {
		char *terminated = tarn_alloc(text->len + 1);
		memcpy(terminated, text->data, (size_t)text->len);
		double number = strtod(terminated, NULL);
		if (!isinf(number) || is_literal(text, "inf") || is_literal(text, "-inf")) {
			Union *result = tarn_alloc(sizeof(Union));
			result->tag = numberTag;
			result->value = number_to_slot(number);
			return (slot)result;
		}
	}

	slot error = tarn_error_new((slot)str_from_cstring(MESSAGE_INVALID_NUMBER), errorID);
	List *parts = ((ErrorEntry *)((List *)error)->items[0])->parts;
	list_push(parts, source);
	Union *result = tarn_alloc(sizeof(Union));
	result->tag = errorTag;
	result->value = error;
	return (slot)result;
}
