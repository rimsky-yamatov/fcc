#include <stdio.h>
#include <string.h>

static long fill(int n) {
	int a[n];
	long s = 0;
	int i;
	for (i = 0; i < n; i++) a[i] = i * i;
	for (i = 0; i < n; i++) s += a[i];
	return s + (long)sizeof a + (int)(sizeof a / sizeof a[0]);
}
static void mat(int rows) {
	int m[rows][3];
	int r, c;
	for (r = 0; r < rows; r++) for (c = 0; c < 3; c++) m[r][c] = r * 10 + c;
	printf("%d %d %d\n", m[rows - 1][2], m[1][1], (int)sizeof m);
}
int main(void) {
	char buf[3];
	int k = 5;
	printf("%ld %ld %ld\n", fill(1), fill(10), fill(1000));
	mat(4);
	{ char s[k + 20]; strcpy(s, "variable"); printf("%s %d\n", s, (int)strlen(s)); }
	{ int big[20000]; big[19999] = 7; printf("%d\n", big[19999]); }
	{ long huge[k * 4000]; huge[k * 4000 - 1] = 9; printf("%ld %d\n", huge[19999], (int)sizeof huge); }
	(void)buf;
	return 0;
}
