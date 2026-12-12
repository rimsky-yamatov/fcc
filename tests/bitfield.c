#include <stdio.h>

struct Flags {
	unsigned a : 3;
	unsigned b : 5;
	int c : 4;
	unsigned : 0;
	unsigned d : 7;
	char e;
	long f : 40;
	unsigned g : 1;
};
struct Packed { unsigned lo : 4; unsigned hi : 4; };
union U { unsigned raw; struct { unsigned x : 8; unsigned y : 8; } p; };
static struct Flags gf = { 5, 17, -3, 100, 'z', -123456789012L, 1 };

int main(void) {
	struct Flags f = { 1, 2, 3, 4, 'q', 5, 0 };
	struct Packed p;
	union U u;
	int i;
	printf("%d %d %d %d %d %ld %d\n", f.a, f.b, f.c, f.d, f.e, f.f, f.g);
	printf("%d %d %d %d %d %ld %d\n", gf.a, gf.b, gf.c, gf.d, gf.e, gf.f, gf.g);
	f.a = 9; f.b = 33; f.c = -9; f.d = 255; f.f = -1; f.g = 3;
	printf("%d %d %d %d %ld %d\n", f.a, f.b, f.c, f.d, f.f, f.g);
	f.a += 3; f.b++; f.c--; f.c *= 2; f.d >>= 2;
	printf("%d %d %d %d\n", f.a, f.b, f.c, f.d);
	i = (f.a = 12); printf("%d %d\n", i, f.a);
	p.lo = 0xA; p.hi = 0x5; printf("%x %d\n", *(unsigned char *)&p, (int)sizeof p);
	u.raw = 0x1234; printf("%d %d\n", u.p.x, u.p.y);
	u.p.y = 0xFF; printf("%x\n", u.raw);
	printf("%d %d\n", (int)sizeof(struct Flags), (int)sizeof(union U));
	return 0;
}
