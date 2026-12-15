/* compiled with fcc -c, called from gcc-compiled code */
#include <stdarg.h>

typedef struct { long a, b; } Pair;        /* two INTEGER eightbytes: registers */
typedef struct { double x, y; } Vec;        /* two SSE eightbytes: xmm0/xmm1 */
typedef struct { int i; float f; } Mixed;   /* INTEGER + SSE share one eightbyte */
typedef struct { char big[40]; long tail; } Big;   /* MEMORY */
typedef struct { long a; double d; } IntDbl;  /* INTEGER, SSE */

long counter = 5;
static long hidden_counter = 100;
extern long host_scale;                     /* defined by the gcc side */
extern long host_add(long a, long b);       /* implemented by gcc */
extern int printf(const char *fmt, ...);    /* glibc */

long sum8(long a, long b, long c, long d, long e, long f, long g, long h) { return a + 2*b + 3*c + 4*d + 5*e + 6*f + 7*g + 8*h; }
double mix(int a, double b, long c, float d, double e, char f) { return a + b + c + d + e + f; }
double many_dbl(double a, double b, double c, double d, double e, double f, double g, double h, double i, double j) { return a+b+c+d+e+f+g+h+i+j; }
float fl(float x, float y) { return x * y; }
Pair mkpair(long a, long b) { Pair p = { a + 1, b + 2 }; return p; }
long pair_sum(Pair p) { return p.a * 10 + p.b; }
Vec vec_add(Vec u, Vec v) { Vec r = { u.x + v.x, u.y + v.y }; return r; }
Mixed mixed(Mixed m) { m.i += 1; m.f *= 2; return m; }
IntDbl intdbl(IntDbl v) { v.a *= 3; v.d += 0.5; return v; }
Big big(Big b) { int i; for (i = 0; i < 40; i++) b.big[i] += 1; b.tail *= 2; return b; }
long big_sum(Big b) { long s = b.tail; int i; for (i = 0; i < 40; i++) s += b.big[i]; return s; }
long vsum(int n, ...) {
	va_list ap; long s = 0; int i;
	va_start(ap, n);
	for (i = 0; i < n; i++) s += va_arg(ap, long);
	va_end(ap);
	return s;
}
double vdbl(int n, ...) {
	va_list ap; double s = 0; int i;
	va_start(ap, n);
	for (i = 0; i < n; i++) s += va_arg(ap, double);
	va_end(ap);
	return s;
}
long vmixed(const char *fmt, ...) {
	va_list ap; long s = 0;
	va_start(ap, fmt);
	for (; *fmt; fmt++) {
		if (*fmt == 'i') s += va_arg(ap, int);
		else if (*fmt == 'l') s += va_arg(ap, long);
		else if (*fmt == 'd') s += (long)va_arg(ap, double);
		else if (*fmt == 'p') { Pair p = va_arg(ap, Pair); s += p.a + p.b; }
	}
	va_end(ap);
	return s;
}
long apply(long (*fn)(long, long), long x, long y) { return fn(x, y) + counter; }
long use_host(long v) { return host_add(v, host_scale) + hidden_counter; }
int say(const char *who) { return printf("hello %s from fcc, %d %.2f\n", who, 42, 2.5); }
