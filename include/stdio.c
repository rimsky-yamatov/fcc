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

int fgetc(FILE *f)
{
	init_streams();
	if (f->unget) {
		int c = f->unget - 1;
		f->unget = 0;
		return c;
	}
	if (f == stdin)
		flush_one(stdout);
	if (f->rpos >= f->rlen) {
		long n = fcc_sys_read(f->fd, f->rbuf, sizeof(f->rbuf));
		if (n < 0) {
			f->err = 1;
			return EOF;
		}
		if (n == 0) {
			f->eof = 1;
			return EOF;
		}
		f->rpos = 0;
		f->rlen = (int)n;
	}
	return f->rbuf[f->rpos++];
}

int getc(FILE *f) { return fgetc(f); }
int getchar(void) { return fgetc(stdin); }

int ungetc(int c, FILE *f)
{
	if (c == EOF || f->unget)
		return EOF;
	f->unget = c + 1;
	f->eof = 0;
	return c;
}

char *fgets(char *buf, int n, FILE *f)
{
	int i = 0;
	if (n <= 0)
		return 0;
	while (i < n - 1) {
		int c = fgetc(f);
		if (c == EOF)
			break;
		buf[i++] = (char)c;
		if (c == '\n')
			break;
	}
	if (i == 0)
		return 0;
	buf[i] = 0;
	return buf;
}

size_t fread(void *p, size_t size, size_t n, FILE *f)
{
	unsigned char *b = p;
	size_t total = size * n;
	size_t i;
	for (i = 0; i < total; i++) {
		int c = fgetc(f);
		if (c == EOF)
			return size ? i / size : 0;
		b[i] = (unsigned char)c;
	}
	return n;
}

int feof(FILE *f) { return f->eof; }
int ferror(FILE *f) { return f->err; }

FILE *fopen(const char *path, const char *mode)
{
	int m = 0;
	int i;
	long fd;
	init_streams();
	if (mode[0] == 'w')
		m = 1;
	else if (mode[0] == 'a')
		m = 2;
	else if (mode[0] != 'r')
		return 0;
	for (i = 3; i < MAX_FILES; i++) {
		if (!files[i].used)
			break;
	}
	if (i == MAX_FILES)
		return 0;
	fd = fcc_sys_open(path, m);
	if (fd < 0)
		return 0;
	memset(&files[i], 0, sizeof(files[i]));
	files[i].used = 1;
	files[i].fd = fd;
	return &files[i];
}

int fclose(FILE *f)
{
	int r = flush_one(f);
	if (f->fd > 2 && fcc_sys_close(f->fd) != 0)
		r = EOF;
	f->used = 0;
	return r;
}

/* ---- formatted output ---- */

struct sink {
	void (*put)(struct sink *, char);
	FILE *file;
	char *buf;
	size_t cap;
	size_t len;
};

static void put_file(struct sink *s, char c)
{
	fputc((unsigned char)c, s->file);
	s->len++;
}

static void put_buf(struct sink *s, char c)
{
	if (s->cap > 0 && s->len + 1 < s->cap)
		s->buf[s->len] = c;
	s->len++;
}

static void pad(struct sink *s, char c, int n)
{
	while (n-- > 0)
		s->put(s, c);
}

static void emit_number(struct sink *s, unsigned long v, int neg, int base, int upper,
			int width, int prec, int left, int zero, int plus, int space, const char *prefix)
{
	char digits[24];
	int nd = 0;
	int len;
	int zeros;
	const char *alpha = upper ? "0123456789ABCDEF" : "0123456789abcdef";
	char sign = 0;
	int plen = 0;
	if (neg)
		sign = '-';
	else if (plus)
		sign = '+';
	else if (space)
		sign = ' ';
	while (prefix && prefix[plen])
		plen++;
	if (v == 0 && prec != 0)
		digits[nd++] = '0';
	while (v) {
		digits[nd++] = alpha[v % (unsigned long)base];
		v /= (unsigned long)base;
	}
	zeros = prec > nd ? prec - nd : 0;
	len = nd + zeros + (sign ? 1 : 0) + plen;
	if (zero && !left && prec < 0 && width > len)
		zeros += width - len, len = width;
	if (!left)
		pad(s, ' ', width - len);
	if (sign)
		s->put(s, sign);
	while (plen-- > 0)
		s->put(s, *prefix++);
	pad(s, '0', zeros);
	while (nd > 0)
		s->put(s, digits[--nd]);
	if (left)
		pad(s, ' ', width - len);
}
