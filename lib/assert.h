#ifndef _FCC_ASSERT_H
#define _FCC_ASSERT_H

void __fcc_assert_fail(const char *expr, const char *file, int line);

#ifdef NDEBUG
#define assert(e) ((void)0)
#else
#define assert(e) ((e) ? (void)0 : __fcc_assert_fail(#e, __FILE__, __LINE__))
#endif

#endif
