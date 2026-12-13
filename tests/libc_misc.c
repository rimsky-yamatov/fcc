#include <stdio.h>
#include <string.h>
#include <stdlib.h>
#include <setjmp.h>
#include <time.h>

static jmp_buf env;
static int depth;
static void thrower(int n) { depth = n; if (n == 3) longjmp(env, 42); thrower(n + 1); }

int main(void) {
	char text[] = "alpha, beta;gamma  delta";
	char *tok; int n = 0;
	time_t t = 1700000000; struct tm *tm = gmtime(&t); struct tm copy; div_t d = div(-17, 5);
	int r = setjmp(env);
	if (r == 0) { printf("first\n"); thrower(0); printf("not reached\n"); }
	else printf("jumped %d depth %d\n", r, depth);
	for (tok = strtok(text, ", ;"); tok; tok = strtok(0, ", ;")) printf("<%s>", tok), n++;
	printf(" %d\n", n);
	printf("%d %d %d\n", strcasecmp("HeLLo", "hello"), strncasecmp("abcX", "abcY", 3), strcasecmp("a", "b") < 0);
	printf("%s | %d\n", strerror(2), (int)strnlen("hello", 3));
	printf("%d-%02d-%02d %02d:%02d:%02d wday %d yday %d\n", tm->tm_year + 1900, tm->tm_mon + 1, tm->tm_mday, tm->tm_hour, tm->tm_min, tm->tm_sec, tm->tm_wday, tm->tm_yday);
	copy = *tm; printf("%ld\n", (long)mktime(&copy));
	printf("%d %d\n", d.quot, d.rem);
	{ time_t now = time(0); clock_t c = clock(); printf("%d %d\n", now > 1700000000, c >= 0); }
	return 0;
}
