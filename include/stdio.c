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

/* ---- floating-point conversion ---- */

#define DBUF 400

static int fmt_fixed(char *out, double v, int prec)
{
	unsigned long ip;
	char frac[64];
	char ibuf[24];
	int n = 0, i, k = 0, carry;
	double f;
	if (prec > 50)
		prec = 50;
	ip = (unsigned long)v;
	f = v - (double)ip;
	for (i = 0; i < prec; i++) {
		int d;
		f *= 10.0;
		d = (int)f;
		frac[i] = (char)('0' + d);
		f -= d;
	}
	if (f > 0.5)
		carry = 1;
	else if (f == 0.5)
		carry = prec > 0 ? (frac[prec - 1] - '0') & 1 : (int)(ip & 1);
	else
		carry = 0;
	for (i = prec - 1; i >= 0 && carry; i--) {
		if (frac[i] == '9')
			frac[i] = '0';
		else {
			frac[i]++;
			carry = 0;
		}
	}
	if (carry)
		ip++;
	if (ip == 0)
		ibuf[k++] = '0';
	while (ip) {
		ibuf[k++] = (char)('0' + ip % 10);
		ip /= 10;
	}
	while (k > 0)
		out[n++] = ibuf[--k];
	if (prec > 0) {
		out[n++] = '.';
		for (i = 0; i < prec; i++)
			out[n++] = frac[i];
	}
	out[n] = 0;
	return n;
}

/* exact decimal expansion of an integral double >= 2^63 */
static int fmt_big(char *out, double v, int prec)
{
	unsigned long limbs[40];
	unsigned long bits = 0;
	unsigned long m;
	int nl = 0, e, i, n = 0;
	char tmp[16];
	{
		union {
			double d;
			unsigned long u;
		} b;
		b.d = v;
		bits = b.u;
	}
	m = (bits & 0xfffffffffffffUL) | 0x10000000000000UL;
	e = (int)((bits >> 52) & 0x7ff) - 1075;
	while (m) {
		limbs[nl++] = m % 1000000000UL;
		m /= 1000000000UL;
	}
	while (e > 0) {
		int sh = e > 29 ? 29 : e;
		unsigned long carry = 0;
		for (i = 0; i < nl; i++) {
			unsigned long t = (limbs[i] << sh) + carry;
			limbs[i] = t % 1000000000UL;
			carry = t / 1000000000UL;
		}
		while (carry) {
			limbs[nl++] = carry % 1000000000UL;
			carry /= 1000000000UL;
		}
		e -= sh;
	}
	for (i = nl - 1; i >= 0; i--) {
		int k = 0, j;
		unsigned long t = limbs[i];
		for (j = 0; j < 9; j++) {
			tmp[k++] = (char)('0' + t % 10);
			t /= 10;
		}
		while (k > 0) {
			char c = tmp[--k];
			if (i == nl - 1 && n == 0 && c == '0' && k > 0)
				continue;
			out[n++] = c;
		}
	}
	if (prec > 50)
		prec = 50;
	if (prec > 0) {
		out[n++] = '.';
		for (i = 0; i < prec; i++)
			out[n++] = '0';
	}
	out[n] = 0;
	return n;
}

/* normalises v (> 0) into [1, 10) and returns the decimal exponent */
static int normalise(double *vp)
{
	double v = *vp;
	int e = 0;
	while (v >= 1e16) {
		v /= 1e16;
		e += 16;
	}
	while (v >= 10.0) {
		v /= 10.0;
		e++;
	}
	while (v < 1e-15 && v > 0) {
		v *= 1e16;
		e -= 16;
	}
	while (v < 1.0 && v > 0) {
		v *= 10.0;
		e--;
	}
	*vp = v;
	return e;
}

static int fmt_exp(char *out, double v, int prec, int upper)
{
	int e = 0, n, i;
	char mant[DBUF];
	if (v != 0)
		e = normalise(&v);
	fmt_fixed(mant, v, prec);
	if (mant[0] == '1' && mant[1] == '0' && v >= 9.5) {
		/* rounding carried into a new digit: 9.99 -> 10.0 */
		fmt_fixed(mant, v / 10.0, prec);
		e++;
	}
	n = 0;
	for (i = 0; mant[i]; i++)
		out[n++] = mant[i];
	out[n++] = upper ? 'E' : 'e';
	if (e < 0) {
		out[n++] = '-';
		e = -e;
	} else
		out[n++] = '+';
	if (e >= 100)
		out[n++] = (char)('0' + e / 100);
	out[n++] = (char)('0' + e / 10 % 10);
	out[n++] = (char)('0' + e % 10);
	out[n] = 0;
	return n;
}

static void strip_zeros(char *buf)
{
	char *dot = strchr(buf, '.');
	char *end;
	char *e = strpbrk(buf, "eE");
	int tail = 0;
	char save[16];
	if (!dot)
		return;
	if (e) {
		strcpy(save, e);
		*e = 0;
		tail = 1;
	}
	end = buf + strlen(buf) - 1;
	while (end > dot && *end == '0')
		*end-- = 0;
	if (end == dot)
		*end = 0;
	if (tail)
		strcat(buf, save);
}

static void emit_double(struct sink *s, double v, char conv, int width, int prec,
			int left, int zero, int plus, int space, int alt)
{
	char buf[DBUF];
	const char *special = 0;
	int upper = conv == 'F' || conv == 'E' || conv == 'G';
	int neg = 0, len, i, padn;
	char sign = 0;
	if (v != v)
		special = upper ? "NAN" : "nan";
	else if (v > 1.7976931348623157e308 || v < -1.7976931348623157e308) {
		special = upper ? "INF" : "inf";
		neg = v < 0;
	}
	if (!special && (v < 0 || (v == 0 && 1.0 / v < 0))) {
		neg = 1;
		v = -v;
	}
	if (prec < 0)
		prec = 6;
	if (special) {
		strcpy(buf, special);
		zero = 0;
	} else if (conv == 'f' || conv == 'F') {
		if (v >= 1.8e19)
			fmt_big(buf, v, prec);
		else
			fmt_fixed(buf, v, prec);
	} else if (conv == 'e' || conv == 'E') {
		fmt_exp(buf, v, prec, upper);
	} else {
		int p = prec == 0 ? 1 : prec;
		int x = 0;
		double m = v;
		char probe[DBUF];
		if (v != 0)
			x = normalise(&m);
		fmt_exp(probe, v, p - 1, upper);
		{
			char *ep = strpbrk(probe, "eE");
			x = ep ? atoi(ep + 1) : x;
		}
		if (x < -4 || x >= p)
			strcpy(buf, probe);
		else if (v >= 1.8e19)
			strcpy(buf, probe);
		else
			fmt_fixed(buf, v, p - 1 - x);
		if (!alt)
			strip_zeros(buf);
	}
	if (neg)
		sign = '-';
	else if (plus)
		sign = '+';
	else if (space)
		sign = ' ';
	len = (int)strlen(buf) + (sign ? 1 : 0);
	padn = width > len ? width - len : 0;
	if (!left && !zero)
		pad(s, ' ', padn);
	if (sign)
		s->put(s, sign);
	if (!left && zero)
		pad(s, '0', padn);
	for (i = 0; buf[i]; i++)
		s->put(s, buf[i]);
	if (left)
		pad(s, ' ', padn);
}

static void format(struct sink *s, const char *fmt, va_list ap)
{
	for (; *fmt; fmt++) {
		int left = 0, zero = 0, plus = 0, space = 0, alt = 0;
		int width = 0, prec = -1, lng = 0;
		char c;
		if (*fmt != '%') {
			s->put(s, *fmt);
			continue;
		}
		fmt++;
		for (;; fmt++) {
			if (*fmt == '-')
				left = 1;
			else if (*fmt == '0')
				zero = 1;
			else if (*fmt == '+')
				plus = 1;
			else if (*fmt == ' ')
				space = 1;
			else if (*fmt == '#')
				alt = 1;
			else
				break;
		}
		if (*fmt == '*') {
			width = va_arg(ap, int);
			if (width < 0) {
				left = 1;
				width = -width;
			}
			fmt++;
		} else {
			while (*fmt >= '0' && *fmt <= '9')
				width = width * 10 + (*fmt++ - '0');
		}
		if (*fmt == '.') {
			fmt++;
			prec = 0;
			if (*fmt == '*') {
				prec = va_arg(ap, int);
				fmt++;
			} else {
				while (*fmt >= '0' && *fmt <= '9')
					prec = prec * 10 + (*fmt++ - '0');
			}
		}
		for (;; fmt++) {
			if (*fmt == 'l')
				lng = 2;
			else if (*fmt == 'z' || *fmt == 't' || *fmt == 'j')
				lng = 2;
			else if (*fmt == 'h')
				lng = lng < 0 ? -2 : -1;
			else
				break;
		}
		c = *fmt;
		if (c == 0)
			break;
		switch (c) {
		case 'd':
		case 'i': {
			long v = lng == 2 ? va_arg(ap, long) : va_arg(ap, int);
			if (lng == -1)
				v = (short)v;
			else if (lng == -2)
				v = (signed char)v;
			emit_number(s, v < 0 ? -(unsigned long)v : (unsigned long)v, v < 0, 10, 0,
				    width, prec, left, zero, plus, space, 0);
			break;
		}
		case 'u':
		case 'x':
		case 'X':
		case 'o': {
			unsigned long v = lng == 2 ? va_arg(ap, unsigned long) : va_arg(ap, unsigned int);
			int base = c == 'u' ? 10 : c == 'o' ? 8 : 16;
			const char *prefix = 0;
			if (lng == -1)
				v = (unsigned short)v;
			else if (lng == -2)
				v = (unsigned char)v;
			if (alt && v != 0 && base == 16)
				prefix = c == 'X' ? "0X" : "0x";
			emit_number(s, v, 0, base, c == 'X', width, prec, left, zero, 0, 0, prefix);
			break;
		}
		case 'p': {
			unsigned long v = (unsigned long)va_arg(ap, void *);
			emit_number(s, v, 0, 16, 0, width, -1, left, 0, 0, 0, "0x");
			break;
		}
		case 'f':
		case 'F':
		case 'e':
		case 'E':
		case 'g':
		case 'G':
			emit_double(s, va_arg(ap, double), c, width, prec, left, zero, plus, space, alt);
			break;
		case 'c':
			if (!left)
				pad(s, ' ', width - 1);
			s->put(s, (char)va_arg(ap, int));
			if (left)
				pad(s, ' ', width - 1);
			break;
		case 's': {
			const char *str = va_arg(ap, const char *);
			int n = 0;
			int slen;
			if (!str)
				str = "(null)";
			while (str[n] && (prec < 0 || n < prec))
				n++;
			slen = n;
			if (!left)
				pad(s, ' ', width - slen);
			while (n-- > 0)
				s->put(s, *str++);
			if (left)
				pad(s, ' ', width - slen);
			break;
		}
		case '%':
			s->put(s, '%');
			break;
		default:
			s->put(s, '%');
			s->put(s, c);
			break;
		}
	}
}

int vsnprintf(char *buf, size_t n, const char *fmt, va_list ap)
{
	struct sink s;
	s.put = put_buf;
	s.buf = buf;
	s.cap = n;
	s.len = 0;
	format(&s, fmt, ap);
	if (n > 0)
		buf[s.len < n ? s.len : n - 1] = 0;
	return (int)s.len;
}

int vsprintf(char *buf, const char *fmt, va_list ap)
{
	return vsnprintf(buf, (size_t)0x7fffffff, fmt, ap);
}

int vfprintf(FILE *f, const char *fmt, va_list ap)
{
	struct sink s;
	s.put = put_file;
	s.file = f;
	s.len = 0;
	format(&s, fmt, ap);
	return (int)s.len;
}

int vprintf(const char *fmt, va_list ap)
{
	return vfprintf(stdout, fmt, ap);
}

int printf(const char *fmt, ...)
{
	va_list ap;
	int r;
	va_start(ap, fmt);
	r = vfprintf(stdout, fmt, ap);
	va_end(ap);
	return r;
}

int fprintf(FILE *f, const char *fmt, ...)
{
	va_list ap;
	int r;
	va_start(ap, fmt);
	r = vfprintf(f, fmt, ap);
	va_end(ap);
	return r;
}

int sprintf(char *buf, const char *fmt, ...)
{
	va_list ap;
	int r;
	va_start(ap, fmt);
	r = vsnprintf(buf, (size_t)0x7fffffff, fmt, ap);
	va_end(ap);
	return r;
}

int snprintf(char *buf, size_t n, const char *fmt, ...)
{
	va_list ap;
	int r;
	va_start(ap, fmt);
	r = vsnprintf(buf, n, fmt, ap);
	va_end(ap);
	return r;
}
