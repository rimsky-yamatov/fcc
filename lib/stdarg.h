#ifndef _FCC_STDARG_H
#define _FCC_STDARG_H

#if defined(_WIN32)
/* Microsoft x64: arguments live in consecutive 8-byte slots. */
typedef char *va_list;
#else
/* System V AMD64: a one-element array of the register save descriptor. */
typedef struct __fcc_va_list_tag {
	unsigned int gp_offset;
	unsigned int fp_offset;
	void *overflow_arg_area;
	void *reg_save_area;
} va_list[1];
#endif

#define va_start(ap, last) __builtin_va_start(ap, last)
#define va_arg(ap, type) __builtin_va_arg(ap, type)
#define va_end(ap) __builtin_va_end(ap)
#define va_copy(dst, src) __builtin_va_copy(dst, src)

#endif
