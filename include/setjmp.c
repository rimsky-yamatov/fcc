#include <setjmp.h>

/*
 * Every function keeps its caller's frame pointer at [rbp], the return
 * address at [rbp+8] and the caller's stack pointer after the return at
 * rbp+16, so a jump buffer only has to remember those three values.
 */

int setjmp(jmp_buf env)
{
	long *fp = (long *)__builtin_frame();
	env[0] = fp[0];
	env[1] = fp[1];
	env[2] = (long)fp + 16;
	return 0;
}

void longjmp(jmp_buf env, int val)
{
	__builtin_jump((void *)env[0], (void *)env[2], (void *)env[1], val ? val : 1);
}
