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
