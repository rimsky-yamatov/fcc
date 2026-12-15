/* compiled with gcc, linked against the fcc object */
#include <stdio.h>
#include <string.h>
#include <stdarg.h>

typedef struct { long a, b; } Pair;
typedef struct { double x, y; } Vec;
typedef struct { int i; float f; } Mixed;
typedef struct { char big[40]; long tail; } Big;
typedef struct { long a; double d; } IntDbl;

extern long counter;
long host_scale = 7;
long host_add(long a, long b) { return a + b; }
static long mul(long a, long b) { return a * b; }

long sum8(long, long, long, long, long, long, long, long);
double mix(int, double, long, float, double, char);
double many_dbl(double, double, double, double, double, double, double, double, double, double);
float fl(float, float);
Pair mkpair(long, long);
long pair_sum(Pair);
Vec vec_add(Vec, Vec);
Mixed mixed(Mixed);
IntDbl intdbl(IntDbl);
Big big(Big);
long big_sum(Big);
long vsum(int, ...);
double vdbl(int, ...);
long vmixed(const char *, ...);
long apply(long (*)(long, long), long, long);
long use_host(long);
int say(const char *);

int main(void) {
	Pair p = mkpair(10, 20); Vec v = vec_add((Vec){1.5, 2.5}, (Vec){0.25, 0.5});
	Mixed m = mixed((Mixed){4, 1.25f}); IntDbl id = intdbl((IntDbl){7, 1.0});
	Big b; Big r; int i;
	for (i = 0; i < 40; i++) b.big[i] = (char)i; b.tail = 21;
	r = big(b);
	printf("%ld\n", sum8(1, 2, 3, 4, 5, 6, 7, 8));
	printf("%.2f %.2f %.2f\n", mix(1, 2.5, 3, 4.5f, 5.25, 6), many_dbl(1, 2, 3, 4, 5, 6, 7, 8, 9, 10), (double)fl(1.5f, 4.0f));
	printf("%ld %ld %ld\n", p.a, p.b, pair_sum(p));
	printf("%.2f %.2f\n", v.x, v.y);
	printf("%d %.2f\n", m.i, (double)m.f);
	printf("%ld %.2f\n", id.a, id.d);
	printf("%d %d %ld %ld %ld\n", r.big[0], r.big[39], r.tail, big_sum(b), big_sum(r));
	printf("%ld %ld\n", vsum(3, 10L, 20L, 30L), vsum(9, 1L, 2L, 3L, 4L, 5L, 6L, 7L, 8L, 9L));
	printf("%.2f %.2f\n", vdbl(2, 1.5, 2.5), vdbl(10, 1., 2., 3., 4., 5., 6., 7., 8., 9., 10.));
	printf("%ld %ld\n", vmixed("ildp", 1, 2L, 3.9, p), vmixed("iiiiiiiiii", 1, 2, 3, 4, 5, 6, 7, 8, 9, 10));
	printf("%ld %ld\n", apply(mul, 6, 7), use_host(1));
	counter = 50; printf("%ld\n", apply(host_add, 1, 2));
	say("gcc");
	fflush(stdout);
	return 0;
}
