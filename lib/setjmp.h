#ifndef _FCC_SETJMP_H
#define _FCC_SETJMP_H

typedef long jmp_buf[4];

int setjmp(jmp_buf env);
void longjmp(jmp_buf env, int val);

#endif
