#include <stdio.h>

static int add(a, b)
int a;
int b;
{
	return a + b;
}

static long scale(p, n, f)
long *p;
int n;
long f;
{
	long s = 0;
	while (n--) s += *p++ * f;
	return s;
}

static char first(s) char *s; { return *s; }

int main(void) {
	long v[3] = { 1, 2, 3 };
	printf("%d %ld %c\n", add(2, 3), scale(v, 3, 10), first("xyz"));
	return 0;
}
