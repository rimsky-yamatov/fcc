#ifndef _FCC_SYS_H
#define _FCC_SYS_H

/* Thin operating system layer used by the C library bodies in include/. */

long fcc_sys_write(long fd, const void *buf, unsigned long n);
long fcc_sys_read(long fd, void *buf, unsigned long n);
/* mode: 0 = read, 1 = write (create, truncate), 2 = append. Returns -1 on error. */
long fcc_sys_open(const char *path, int mode);
int fcc_sys_close(long fd);
/* Returns zero-filled memory or 0 on failure. */
void *fcc_sys_alloc(unsigned long n);
void fcc_sys_exit(int status);
/* whence: 0 = start, 1 = current, 2 = end. Returns the new offset or -1. */
long fcc_sys_seek(long fd, long off, int whence);
int fcc_sys_remove(const char *path);
/* Nanoseconds since the Unix epoch. */
long fcc_sys_time_ns(void);
/* Value of an environment variable or 0. */
char *fcc_sys_getenv(const char *name);

#endif
