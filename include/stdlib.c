#include <stdlib.h>
#include <string.h>
#include <ctype.h>
#include <errno.h>
#include <fcc_sys.h>

/* ---- memory allocator: first fit over a list of blocks ---- */

struct block {
	unsigned long size; /* payload size */
	struct block *next;
	unsigned long free;
	unsigned long pad;
};

#define HDR 32
#define CHUNK (1024 * 1024)

static struct block *head;
static struct block *tail;

static unsigned long round16(unsigned long n)
{
	return (n + 15) & ~15UL;
}

static struct block *grow(unsigned long need)
{
	unsigned long total = need + HDR;
	struct block *b;
	if (total < CHUNK)
		total = CHUNK;
	total = (total + 4095) & ~4095UL;
	b = fcc_sys_alloc(total);
	if (!b)
		return 0;
	b->size = total - HDR;
	b->free = 1;
	b->next = 0;
	if (tail)
		tail->next = b;
	else
		head = b;
	tail = b;
	return b;
}

void *malloc(size_t n)
{
	struct block *b;
	if (n == 0)
		n = 1;
	n = round16(n);
	for (b = head; b; b = b->next) {
		if (b->free && b->size >= n)
			break;
	}
	if (!b) {
		b = grow(n);
		if (!b) {
			errno = ENOMEM;
			return 0;
		}
	}
	if (b->size >= n + HDR + 16) {
		struct block *rest = (struct block *)((char *)b + HDR + n);
		rest->size = b->size - n - HDR;
		rest->free = 1;
		rest->next = b->next;
		b->next = rest;
		if (tail == b)
			tail = rest;
		b->size = n;
	}
	b->free = 0;
	return (char *)b + HDR;
}

void free(void *p)
{
	struct block *b;
	if (!p)
		return;
	((struct block *)((char *)p - HDR))->free = 1;
	for (b = head; b; b = b->next) {
		while (b->free && b->next && b->next->free &&
		       (char *)b + HDR + b->size == (char *)b->next) {
			if (tail == b->next)
				tail = b;
			b->size += HDR + b->next->size;
			b->next = b->next->next;
		}
	}
}

void *calloc(size_t count, size_t size)
{
	size_t n = count * size;
	void *p = malloc(n);
	if (p)
		memset(p, 0, n);
	return p;
}

void *realloc(void *p, size_t n)
{
	struct block *b;
	void *q;
	if (!p)
		return malloc(n);
	b = (struct block *)((char *)p - HDR);
	if (b->size >= n)
		return p;
	q = malloc(n);
	if (!q)
		return 0;
	memcpy(q, p, b->size);
	free(p);
	return q;
}

/* ---- process termination ---- */

void (*__fcc_exit_hook)(void);

static void (*exit_handlers[32])(void);
static int nhandlers;

int atexit(void (*fn)(void))
{
	if (nhandlers >= 32)
		return -1;
	exit_handlers[nhandlers++] = fn;
	return 0;
}

void exit(int status)
{
	while (nhandlers > 0)
		exit_handlers[--nhandlers]();
	if (__fcc_exit_hook)
		__fcc_exit_hook();
	fcc_sys_exit(status);
}

void abort(void)
{
	fcc_sys_exit(134);
}

char *getenv(const char *name)
{
	(void)name;
	return 0;
}

/* ---- integer conversions ---- */

int abs(int v) { return v < 0 ? -v : v; }
long labs(long v) { return v < 0 ? -v : v; }
long long llabs(long long v) { return v < 0 ? -v : v; }

static int digit_value(int c)
{
	if (c >= '0' && c <= '9')
		return c - '0';
	if (c >= 'a' && c <= 'z')
		return c - 'a' + 10;
	if (c >= 'A' && c <= 'Z')
		return c - 'A' + 10;
	return 99;
}

unsigned long strtoul(const char *s, char **end, int base)
{
	unsigned long v = 0;
	int neg = 0;
	int any = 0;
	int overflow = 0;
	const char *p = s;
	while (isspace((unsigned char)*p))
		p++;
	if (*p == '+' || *p == '-') {
		neg = *p == '-';
		p++;
	}
	if ((base == 0 || base == 16) && p[0] == '0' && (p[1] == 'x' || p[1] == 'X') && digit_value(p[2]) < 16) {
		p += 2;
		base = 16;
	} else if (base == 0) {
		base = p[0] == '0' ? 8 : 10;
	}
	while (digit_value((unsigned char)*p) < base) {
		unsigned long d = (unsigned long)digit_value((unsigned char)*p);
		if (v > (0xffffffffffffffffUL - d) / (unsigned long)base)
			overflow = 1;
		v = v * (unsigned long)base + d;
		any = 1;
		p++;
	}
	if (end)
		*end = (char *)(any ? p : s);
	if (overflow) {
		errno = ERANGE;
		return 0xffffffffffffffffUL;
	}
	return neg ? -v : v;
}

long strtol(const char *s, char **end, int base)
{
	const char *p = s;
	int neg = 0;
	unsigned long v;
	while (isspace((unsigned char)*p))
		p++;
	if (*p == '-')
		neg = 1;
	v = strtoul(s, end, base);
	if (!neg && v > 0x7fffffffffffffffUL) {
		errno = ERANGE;
		return 0x7fffffffffffffffL;
	}
	return (long)v;
}

long long strtoll(const char *s, char **end, int base) { return strtol(s, end, base); }
unsigned long long strtoull(const char *s, char **end, int base) { return strtoul(s, end, base); }

int atoi(const char *s) { return (int)strtol(s, 0, 10); }
long atol(const char *s) { return strtol(s, 0, 10); }
