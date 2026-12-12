#include <stdio.h>
#include <math.h>
#include <stdlib.h>

typedef struct { double x, y; float w; } V;
static double dot(V a, V b) { return a.x * b.x + a.y * b.y + a.w * b.w; }
static V scale(V v, double k) { V r = { v.x * k, v.y * k, (float)(v.w * k) }; return r; }
static double table[] = { 0.5, 1.5, 2.5, -1.25 };
static float ftab[3] = { 1.0f, 2.5f, -0.125f };
double gd = 3.0 * 4.0 + 0.5;
float gf = 1 / 3.0f;
static int cmpd(const void *a, const void *b) { double x = *(const double *)a, y = *(const double *)b; return x < y ? -1 : x > y; }

int main(void) {
	V a = { 1.5, 2.0, 0.25f }, b = { 4.0, -1.0, 8.0f };
	double s = 0; float fs = 0; int i; long big = 1L << 53; unsigned long u = 18000000000000000000UL;
	printf("%.3f %.3f\n", dot(a, b), dot(scale(a, 2), b));
	for (i = 0; i < 4; i++) s += table[i] * i;
	for (i = 0; i < 3; i++) fs += ftab[i];
	printf("%.4f %.4f %.4f %.4f\n", s, fs, gd, gf);
	printf("%d %d %d %d\n", (int)2.99, (int)-2.99, (int)(float)7.5f, (char)30.0);
	printf("%.1f %.1f %.1f\n", (double)big, (double)u, (double)(unsigned)4000000000u);
	printf("%lu %ld\n", (unsigned long)1.8e19, (long)-4.5e15);
	printf("%d %d %d %d %d\n", 1.5 < 2.5, 2.5 <= 2.5, 3.0 > 3.5, 0.1 + 0.2 == 0.3, 1.0 != 2.0);
	printf("%d %d\n", isnan(NAN), !!isinf(-INFINITY));
	{ double n = 0.0 / 0.0; printf("%d %d %d\n", n == n, n < 1, n != n); }
	{ double d = 10; d /= 4; d *= 3; d -= 0.5; d++; --d; printf("%.2f\n", d); }
	{ float f = 3; f *= 1.5f; f += 0.25; printf("%.2f %.2f\n", f, f / 2); }
	{ double v[5] = { 3.5, -1.0, 9.25, 0.0, 2.0 }; qsort(v, 5, sizeof(double), cmpd); for (i = 0; i < 5; i++) printf("%g ", v[i]); printf("\n"); }
	printf("%.5f %.5f %.5f\n", sqrt(2.0), pow(2.0, 10.0), exp(0.0));
	printf("%d %d\n", (int)sizeof(double), (int)sizeof(float));
	printf("%d\n", 2.5 ? 1 : 0);
	printf("%.2f %.2f\n", 1 ? 2 : 3.5, 0 ? 2 : 3.5);
	return 0;
}
