#include <stdio.h>

#define MAX(a, b) ({ typeof(a) _a = (a); typeof(b) _b = (b); _a > _b ? _a : _b; })
#define SQ(x) ({ int _t = (x); _t * _t; })

static const char *classify(int c) {
	switch (c) {
	case 'a' ... 'z': return "lower";
	case 'A' ... 'Z': return "upper";
	case '0' ... '9': return "digit";
	case -5 ... -1: return "negative";
	default: return "other";
	}
}
static void who(void) { printf("in %s\n", __func__); }

int main(void) {
	int a = 3, b = 9;
	typeof(a + 1.5) d = 2.5;
	typeof(int *) p = &a;
	printf("%d %d %.1f %d\n", MAX(a, b), SQ(a + 1), d, *p);
	printf("%s %s %s %s %s\n", classify('q'), classify('Q'), classify('7'), classify(-3), classify('#'));
	who();
	printf("%s\n", __FUNCTION__);
	return 0;
}
