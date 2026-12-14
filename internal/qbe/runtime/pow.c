// Port of internal/ir/pow.go, itself Go's pure-Go math.Pow.
// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include <math.h>

#include "tarn.h"

static int is_odd_integer(double x) {
	if (fabs(x) >= 9007199254740992.0) {
		return 0;
	}

	double integerPart;
	double fractionalPart = modf(x, &integerPart);
	return fractionalPart == 0 && ((int64_t)integerPart & 1) == 1;
}

static double exponential_multi(double hi, double lo, int k) {
	const double P1 = 1.66666666666666657415e-01;
	const double P2 = -2.77777777770155933842e-03;
	const double P3 = 6.61375632143793436117e-05;
	const double P4 = -1.65339022054652515390e-06;
	const double P5 = 4.13813679705723846039e-08;

	double r = hi - lo;
	double t = r * r;
	double c = r - t * (P1 + t * (P2 + t * (P3 + t * (P4 + t * P5))));
	double y = 1 - ((lo - (r * c) / (2 - c)) - hi);
	return ldexp(y, k);
}

static double exponential(double x) {
	const double Ln2Hi = 6.93147180369123816490e-01;
	const double Ln2Lo = 1.90821492927058770002e-10;
	const double Log2e = 1.44269504088896338700e+00;
	const double Overflow = 7.09782712893383973096e+02;
	const double Underflow = -7.45133219101941108420e+02;
	const double NearZero = 1.0 / (1 << 28);

	if (isnan(x)) {
		return x;
	}
	if (x > Overflow) {
		return INFINITY;
	}
	if (x < Underflow) {
		return 0;
	}
	if (-NearZero < x && x < NearZero) {
		return 1 + x;
	}

	int k = 0;
	if (x < 0) {
		k = (int)(Log2e * x - 0.5);
	} else if (x > 0) {
		k = (int)(Log2e * x + 0.5);
	}
	double hi = x - (double)k * Ln2Hi;
	double lo = (double)k * Ln2Lo;
	return exponential_multi(hi, lo, k);
}

static double natural_log(double x) {
	const double Ln2Hi = 6.93147180369123816490e-01;
	const double Ln2Lo = 1.90821492927058770002e-10;
	const double L1 = 6.666666666666735130e-01;
	const double L2 = 3.999999999940941908e-01;
	const double L3 = 2.857142874366239149e-01;
	const double L4 = 2.222219843214978396e-01;
	const double L5 = 1.818357216161805012e-01;
	const double L6 = 1.531383769920937332e-01;
	const double L7 = 1.479819860511658591e-01;
	const double Sqrt2 = 1.41421356237309504880168872420969808;

	if (isnan(x) || (isinf(x) && x > 0)) {
		return x;
	}
	if (x < 0) {
		return NAN;
	}
	if (x == 0) {
		return -INFINITY;
	}

	int ki;
	double f1 = frexp(x, &ki);
	if (f1 < Sqrt2 / 2) {
		f1 *= 2;
		ki--;
	}
	double f = f1 - 1;
	double k = (double)ki;

	double s = f / (2 + f);
	double s2 = s * s;
	double s4 = s2 * s2;
	double t1 = s2 * (L1 + s4 * (L3 + s4 * (L5 + s4 * L7)));
	double t2 = s4 * (L2 + s4 * (L4 + s4 * L6));
	double R = t1 + t2;
	double hfsq = 0.5 * f * f;
	return k * Ln2Hi - ((hfsq - (s * (hfsq + R) + k * Ln2Lo)) - f);
}

double tarn_pow(double x, double y) {
	if (y == 0 || x == 1) {
		return 1;
	}
	if (y == 1) {
		return x;
	}
	if (isnan(x) || isnan(y)) {
		return NAN;
	}
	if (x == 0) {
		if (y < 0) {
			if (signbit(x) && is_odd_integer(y)) {
				return -INFINITY;
			}
			return INFINITY;
		}
		if (y > 0) {
			if (signbit(x) && is_odd_integer(y)) {
				return x;
			}
			return 0;
		}
	} else if (isinf(y)) {
		if (x == -1) {
			return 1;
		}
		if ((fabs(x) < 1) == (y > 0)) {
			return 0;
		}
		return INFINITY;
	} else if (isinf(x)) {
		if (x < 0) {
			return tarn_pow(1 / x, -y);
		}
		if (y < 0) {
			return 0;
		}
		if (y > 0) {
			return INFINITY;
		}
	} else if (y == 0.5) {
		return sqrt(x);
	} else if (y == -0.5) {
		return 1 / sqrt(x);
	}

	double integerExponent;
	double fractionalExponent = modf(fabs(y), &integerExponent);
	if (fractionalExponent != 0 && x < 0) {
		return NAN;
	}
	if (integerExponent >= 9223372036854775808.0) {
		if (x == -1) {
			return 1;
		}
		if ((fabs(x) < 1) == (y > 0)) {
			return 0;
		}
		return INFINITY;
	}

	double mantissa = 1.0;
	int64_t binaryExponent = 0;

	if (fractionalExponent != 0) {
		if (fractionalExponent > 0.5) {
			fractionalExponent--;
			integerExponent++;
		}
		mantissa = exponential(fractionalExponent * natural_log(x));
	}

	int baseExponentInt;
	double baseMantissa = frexp(x, &baseExponentInt);
	int64_t baseExponent = baseExponentInt;
	for (int64_t i = (int64_t)integerExponent; i != 0; i >>= 1) {
		if (baseExponent < -(1 << 12) || (1 << 12) < baseExponent) {
			binaryExponent += baseExponent;
			break;
		}
		if ((i & 1) == 1) {
			mantissa *= baseMantissa;
			binaryExponent += baseExponent;
		}
		baseMantissa *= baseMantissa;
		baseExponent <<= 1;
		if (baseMantissa < .5) {
			baseMantissa += baseMantissa;
			baseExponent--;
		}
	}

	if (y < 0) {
		mantissa = 1 / mantissa;
		binaryExponent = -binaryExponent;
	}
	if (binaryExponent > 1 << 20) {
		binaryExponent = 1 << 20;
	} else if (binaryExponent < -(1 << 20)) {
		binaryExponent = -(1 << 20);
	}
	return ldexp(mantissa, (int)binaryExponent);
}
