#include <math.h>

union dbits {
	double d;
	unsigned long u;
};

static double from_bits(unsigned long u)
{
	union dbits b;
	b.u = u;
	return b.d;
}

static unsigned long to_bits(double d)
{
	union dbits b;
	b.d = d;
	return b.u;
}

double fabs(double x) { return from_bits(to_bits(x) & 0x7fffffffffffffffUL); }
double sqrt(double x) { return __builtin_sqrt(x); }

static int is_nan(double x) { return x != x; }
static int is_inf(double x) { return x == HUGE_VAL || x == -HUGE_VAL; }

double trunc(double x)
{
	if (is_nan(x) || is_inf(x) || fabs(x) >= 4503599627370496.0)
		return x;
	return (double)(long)x;
}

double floor(double x)
{
	double t = trunc(x);
	if (t > x)
		t -= 1.0;
	return t;
}

double ceil(double x)
{
	double t = trunc(x);
	if (t < x)
		t += 1.0;
	return t;
}

double round(double x)
{
	if (x < 0)
		return -floor(-x + 0.5);
	return floor(x + 0.5);
}

double fmod(double x, double y)
{
	if (y == 0 || is_nan(x) || is_nan(y) || is_inf(x))
		return NAN;
	if (is_inf(y))
		return x;
	return x - trunc(x / y) * y;
}

double fmin(double x, double y) { return is_nan(x) ? y : is_nan(y) ? x : (x < y ? x : y); }
double fmax(double x, double y) { return is_nan(x) ? y : is_nan(y) ? x : (x > y ? x : y); }
double hypot(double x, double y) { return sqrt(x * x + y * y); }

double ldexp(double x, int e)
{
	while (e > 1000) {
		x *= 8.98846567431158e307;
		e -= 1023;
	}
	while (e < -1000) {
		x *= 1.0 / 8.98846567431158e307;
		e += 1023;
	}
	return x * from_bits((unsigned long)(e + 1023) << 52);
}

double frexp(double x, int *e)
{
	unsigned long u = to_bits(x);
	int ex = (int)((u >> 52) & 0x7ff);
	if (x == 0 || is_nan(x) || is_inf(x)) {
		*e = 0;
		return x;
	}
	if (ex == 0) {
		x *= 18014398509481984.0; /* 2^54 */
		u = to_bits(x);
		ex = (int)((u >> 52) & 0x7ff) - 54;
	}
	*e = ex - 1022;
	return from_bits((u & 0x800fffffffffffffUL) | 0x3fe0000000000000UL);
}

double modf(double x, double *ip)
{
	double t = trunc(x);
	*ip = t;
	return x - t;
}
