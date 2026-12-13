#include <stdio.h>
#include <stddef.h>

struct Normal { char a; int b; short c; };
#pragma pack(push, 1)
struct Pk1 { char a; int b; short c; };
#pragma pack(pop)
#pragma pack(2)
struct Pk2 { char a; int b; char c; };
#pragma pack()
struct __attribute__((packed)) Attr { char a; long b; };
struct After { char a; long b; } __attribute__((packed));
struct Again { char a; int b; };

int main(void) {
	printf("%d %d %d %d %d %d\n", (int)sizeof(struct Normal), (int)sizeof(struct Pk1), (int)sizeof(struct Pk2),
	       (int)sizeof(struct Attr), (int)sizeof(struct After), (int)sizeof(struct Again));
	printf("%d %d %d\n", (int)offsetof(struct Pk1, b), (int)offsetof(struct Pk2, b), (int)offsetof(struct Attr, b));
	return 0;
}
