#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <ctype.h>

typedef struct Node { int key; struct Node *l, *r; } Node;
typedef int (*binop)(int, int);

static int add(int a, int b) { return a + b; }
static int sub(int a, int b) { return a - b; }
static int mul(int a, int b) { return a * b; }
static binop ops[] = { add, sub, mul };
static const char opch[] = "+-*";

static Node *insert(Node *n, int k) {
	if (!n) { n = calloc(1, sizeof(Node)); n->key = k; return n; }
	if (k < n->key) n->l = insert(n->l, k); else n->r = insert(n->r, k);
	return n;
}
static void walk(Node *n, int *out, int *cnt) {
	if (!n) return;
	walk(n->l, out, cnt); out[(*cnt)++] = n->key; walk(n->r, out, cnt);
}
static unsigned hash(const char *s) { unsigned h = 5381; while (*s) h = h * 33 + (unsigned char)*s++; return h; }
static int cmpstr(const void *a, const void *b) { return strcmp(*(char *const *)a, *(char *const *)b); }
static void reverse(char *s) { int i = 0, j = (int)strlen(s) - 1; while (i < j) { char t = s[i]; s[i++] = s[j]; s[j--] = t; } }

int main(void) {
	Node *root = 0; int keys[] = { 50, 30, 70, 20, 40, 60, 80, 35 }; int out[16], cnt = 0, i;
	char *words[] = { "pear", "apple", "fig", "banana" };
	char buf[64];
	long long acc = 1;
	unsigned char bits = 0xA5;
	for (i = 0; i < 8; i++) root = insert(root, keys[i]);
	walk(root, out, &cnt);
	for (i = 0; i < cnt; i++) printf("%d ", out[i]);
	printf("\n");
	for (i = 0; i < 3; i++) printf("9 %c 4 = %d\n", opch[i], ops[i](9, 4));
	qsort(words, 4, sizeof(char *), cmpstr);
	for (i = 0; i < 4; i++) printf("%s ", words[i]);
	printf("\nhash %u %u\n", hash("fcc"), hash(""));
	strcpy(buf, "Hello, World"); reverse(buf);
	for (i = 0; buf[i]; i++) buf[i] = isupper(buf[i]) ? tolower(buf[i]) : toupper(buf[i]);
	printf("%s\n", buf);
	for (i = 1; i <= 20; i++) acc *= i;
	printf("%lld\n", acc);
	bits ^= 0xFF; bits <<= 1; bits |= 3; bits &= ~0x10;
	printf("%d %d\n", bits, (int)(bits >> 2));
	{ int x = 5; int *p = &x; int **pp = &p; **pp += 10; printf("%d\n", x); }
	{ int a[5] = {1,2,3,4,5}; int *p = a + 4; int s = 0; while (p >= a) s = s * 10 + *p--; printf("%d\n", s); }
	return 0;
}
