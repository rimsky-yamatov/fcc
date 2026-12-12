#include <stdlib.h>

extern int main(int argc, char **argv);

void __fcc_start(int argc, char **argv)
{
	exit(main(argc, argv));
}
