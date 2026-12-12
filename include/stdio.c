#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <fcc_sys.h>

struct _fcc_file {
	long fd;
	int used;
	int err;
	int eof;
	int unget;
	int line_buffered;
	int blen;
	int rpos;
	int rlen;
	unsigned char wbuf[512];
	unsigned char rbuf[512];
};

#define MAX_FILES 20

static struct _fcc_file files[MAX_FILES];

FILE *stdin = &files[0];
FILE *stdout = &files[1];
FILE *stderr = &files[2];

extern void (*__fcc_exit_hook)(void);

static int flush_one(FILE *f)
{
	int off = 0;
	while (off < f->blen) {
		long n = fcc_sys_write(f->fd, f->wbuf + off, (unsigned long)(f->blen - off));
		if (n <= 0) {
			f->err = 1;
			f->blen = 0;
			return EOF;
		}
		off += (int)n;
	}
	f->blen = 0;
	return 0;
}

static void flush_all(void)
{
	int i;
	for (i = 0; i < MAX_FILES; i++) {
		if (files[i].used && files[i].blen > 0)
			flush_one(&files[i]);
	}
}

static void init_streams(void)
{
	if (files[1].used)
		return;
	files[0].used = 1;
	files[0].fd = 0;
	files[1].used = 1;
	files[1].fd = 1;
	files[1].line_buffered = 1;
	files[2].used = 1;
	files[2].fd = 2;
	files[2].line_buffered = 1;
	__fcc_exit_hook = flush_all;
}

int fflush(FILE *f)
{
	init_streams();
	if (!f) {
		flush_all();
		return 0;
	}
	return flush_one(f);
}

int fputc(int c, FILE *f)
{
	init_streams();
	f->wbuf[f->blen++] = (unsigned char)c;
	if (f->blen == (int)sizeof(f->wbuf) || (f->line_buffered && (c == '\n' || f == stderr))) {
		if (flush_one(f))
			return EOF;
	}
	return (unsigned char)c;
}

int putc(int c, FILE *f) { return fputc(c, f); }
int putchar(int c) { return fputc(c, stdout); }

int fputs(const char *s, FILE *f)
{
	while (*s) {
		if (fputc((unsigned char)*s, f) == EOF)
			return EOF;
		s++;
	}
	return 0;
}

int puts(const char *s)
{
	if (fputs(s, stdout) == EOF)
		return EOF;
	return fputc('\n', stdout) == EOF ? EOF : 0;
}

size_t fwrite(const void *p, size_t size, size_t n, FILE *f)
{
	const unsigned char *b = p;
	size_t total = size * n;
	size_t i;
	for (i = 0; i < total; i++) {
		if (fputc(b[i], f) == EOF)
			return size ? i / size : 0;
	}
	return n;
}
