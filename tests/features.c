#include <stdio.h>
#include <string.h>
#include <stdlib.h>
#include <stdarg.h>
#include <stdint.h>

typedef struct { int x, y; } Pt;
struct Big { long a[5]; char tag[6]; };
union U { int i; unsigned char b[4]; };
enum Color { RED, GREEN = 5, BLUE };

static int counter;
static int tbl[] = { 1, 2, 3, [6] = 9 };
static const char *names[] = { "zero", "one", "two" };
static Pt origin = { .y = 4 };
static int *gp = &tbl[2];
int (*op)(int, int);

static Pt add_pt(Pt a, Pt b) { Pt r = { a.x + b.x, a.y + b.y }; return r; }
static struct Big make_big(long n) {
	struct Big b;
	int i;
	for (i = 0; i < 5; i++) b.a[i] = n * i;
	strcpy(b.tag, "big");
	return b;
}
static int sum(int n, ...) {
	va_list ap; int s = 0, i;
	va_start(ap, n);
	for (i = 0; i < n; i++) s += va_arg(ap, int);
	va_end(ap);
	return s;
}
static int plus(int a, int b) { return a + b; }
static int times(int a, int b) { return a * b; }
static int next(void) { static int n = 10; return n++; }
static unsigned long fact(unsigned n) { return n <= 1 ? 1 : n * fact(n - 1); }

int main(void) {
	Pt p = add_pt((Pt){1, 2}, origin);
	struct Big b = make_big(3);
	union U u; u.i = 0x01020304;
	int i, acc = 0;
	char c = -3; unsigned char uc = 200; short sh = -2; unsigned u32 = 4000000000u;
	long long big = 1LL << 40;
	int arr[3][4];
	char buf[32];

	printf("pt %d %d\n", p.x, p.y);
	printf("big %ld %ld %s\n", b.a[2], b.a[4], b.tag);
	printf("union %d %d\n", u.b[0], u.b[3]);
	printf("enum %d %d %d\n", RED, GREEN, BLUE);
	printf("tbl %d %d %d %d\n", tbl[0], tbl[2], tbl[6], *gp);
	printf("names %s %s\n", names[1], names[2]);
	printf("sum %d\n", sum(4, 1, 2, 3, 4));
	op = plus; printf("fp %d ", op(3, 4)); op = times; printf("%d\n", op(3, 4));
	{ int a = next(); int b2 = next(); int c2 = next(); printf("static %d %d %d\n", a, b2, c2); }
	printf("fact %lu\n", fact(15));
	printf("chars %d %d %d %u\n", c, uc, sh, u32);
	printf("shift %ld %d %d\n", (long)big, -17 >> 2, (int)(0x80000000u >> 28));
	printf("div %d %d %d %d\n", -7 / 2, -7 % 2, 7 / -2, 7 % -2);
	printf("udiv %u %u\n", u32 / 7, u32 % 7);
	printf("cmp %d %d %d\n", c < 0, uc > 100, (unsigned)c > 100);
	for (i = 0; i < 3; i++) { int j; for (j = 0; j < 4; j++) arr[i][j] = i * 4 + j; }
	printf("arr %d %d %d\n", arr[2][3], arr[1][1], (int)(sizeof arr / sizeof arr[0][0]));
	for (i = 0; i < 20; i++) {
		switch (i % 5) {
		case 0: acc += 1; break;
		case 1: acc += 10;
		case 2: acc += 100; break;
		default: if (i > 10) continue; acc += 1000;
		}
	}
	printf("switch %d\n", acc);
	i = 0; loop: if (++i < 5) goto loop; printf("goto %d\n", i);
	i = 5; do { acc -= i; } while (--i); printf("do %d\n", acc);
	{ char *s = strchr("hello world", 'w'); printf("strchr %s %d\n", s, (int)(s - "hello world")); }
	sprintf(buf, "%d-%s", 12, "x"); printf("buf %s %d\n", buf, (int)strlen(buf));
	printf("tern %d %d\n", 1 ? 2 : 3, 0 ? 2 : 3);
	printf("logic %d %d %d\n", 1 && 0, 0 || 5, !7);
	printf("comp %d\n", (counter += 5, counter *= 2, counter));
	printf("ptr %d\n", (int)(&arr[2][0] - &arr[0][0]));
	printf("hex %#x %X %o %5.3d|%-6s|%6s|\n", 255, 255, 8, 7, "ab", "cd");
	printf("sizes %d %d %d %d\n", (int)sizeof(Pt), (int)sizeof(struct Big), (int)sizeof(union U), (int)sizeof(long));
	{ int *m = malloc(10 * sizeof(int)); for (i = 0; i < 10; i++) m[i] = i * i; printf("heap %d\n", m[9]); free(m); }
	printf("neg %d %u %ld\n", -5, (unsigned)-5, (long)-5);
	return 0;
}
