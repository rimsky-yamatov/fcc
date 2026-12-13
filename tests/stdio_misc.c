#include <stdio.h>
#include <string.h>
#include <stdlib.h>

int main(void) {
	int a, b; unsigned x; long l; double d; float f; char w[16], c; char line[64];
	int n = sscanf("12 -7 ff 123456789012 3.5 2.25e1 word Z", "%d %d %x %ld %lf %f %15s %c", &a, &b, &x, &l, &d, &f, w, &c);
	FILE *fp; long pos;
	printf("%d: %d %d %x %ld %.2f %.2f %s %c\n", n, a, b, x, l, d, f, w, c);
	n = sscanf("key=42;rest", "key=%d;%s", &a, w); printf("%d %d %s\n", n, a, w);
	n = sscanf("abc", "%d", &a); printf("%d\n", n);
	fp = fopen("/tmp/fcc_stdio_test.txt", "w");
	fprintf(fp, "line one\nline two %d\nlast", 3);
	fclose(fp);
	fp = fopen("/tmp/fcc_stdio_test.txt", "r");
	fgets(line, sizeof line, fp); printf("%s", line);
	pos = ftell(fp); printf("pos %ld\n", pos);
	fgets(line, sizeof line, fp); printf("%s", line);
	fseek(fp, 5, SEEK_SET); fgets(line, sizeof line, fp); printf("%s", line);
	fseek(fp, -4, SEEK_END); fgets(line, sizeof line, fp); printf("[%s]\n", line);
	rewind(fp); { int c1 = getc(fp); int c2 = getc(fp); printf("%c%c\n", c1, c2); }
	fclose(fp);
	printf("removed %d\n", remove("/tmp/fcc_stdio_test.txt"));
	printf("%s\n", getenv("FCC_NOT_SET") ? "set" : "unset");
	return 0;
}
