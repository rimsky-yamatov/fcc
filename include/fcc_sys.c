#include <fcc_sys.h>
#include <errno.h>

#if defined(__linux__)

#define SYS_READ 0
#define SYS_WRITE 1
#define SYS_OPEN 2
#define SYS_CLOSE 3
#define SYS_MMAP 9
#define SYS_EXIT_GROUP 231

long fcc_sys_write(long fd, const void *buf, unsigned long n)
{
	return __builtin_syscall(SYS_WRITE, fd, (long)buf, (long)n);
}

long fcc_sys_read(long fd, void *buf, unsigned long n)
{
	return __builtin_syscall(SYS_READ, fd, (long)buf, (long)n);
}

long fcc_sys_open(const char *path, int mode)
{
	long flags = 0;
	long r;
	if (mode == 1)
		flags = 0x241; /* O_WRONLY | O_CREAT | O_TRUNC */
	else if (mode == 2)
		flags = 0x441; /* O_WRONLY | O_CREAT | O_APPEND */
	r = __builtin_syscall(SYS_OPEN, (long)path, flags, 0644);
	if (r < 0) {
		errno = (int)-r;
		return -1;
	}
	return r;
}

int fcc_sys_close(long fd)
{
	return (int)__builtin_syscall(SYS_CLOSE, fd);
}

void *fcc_sys_alloc(unsigned long n)
{
	long r = __builtin_syscall(SYS_MMAP, 0, (long)n, 3, 0x22, -1, 0);
	if (r < 0 && r > -4096)
		return 0;
	return (void *)r;
}

long fcc_sys_seek(long fd, long off, int whence)
{
	long r = __builtin_syscall(8, fd, off, whence);
	return r < 0 ? -1 : r;
}

int fcc_sys_remove(const char *path)
{
	return __builtin_syscall(87, (long)path) < 0 ? -1 : 0;
}

long fcc_sys_time_ns(void)
{
	long ts[2];
	if (__builtin_syscall(228, 0, (long)ts) < 0)
		return 0;
	return ts[0] * 1000000000L + ts[1];
}

void fcc_sys_exit(int status)
{
	__builtin_syscall(SYS_EXIT_GROUP, status);
	for (;;)
		__builtin_trap();
}

#elif defined(__APPLE__)

#define SYS_CLASS 0x2000000
#define SYS_EXIT 1
#define SYS_READ 3
#define SYS_WRITE 4
#define SYS_OPEN 5
#define SYS_CLOSE 6
#define SYS_MMAP 197

long fcc_sys_write(long fd, const void *buf, unsigned long n)
{
	return __builtin_syscall(SYS_CLASS | SYS_WRITE, fd, (long)buf, (long)n);
}

long fcc_sys_read(long fd, void *buf, unsigned long n)
{
	return __builtin_syscall(SYS_CLASS | SYS_READ, fd, (long)buf, (long)n);
}

long fcc_sys_open(const char *path, int mode)
{
	long flags = 0;
	long r;
	if (mode == 1)
		flags = 0x601; /* O_WRONLY | O_CREAT | O_TRUNC */
	else if (mode == 2)
		flags = 0x209; /* O_WRONLY | O_CREAT | O_APPEND */
	r = __builtin_syscall(SYS_CLASS | SYS_OPEN, (long)path, flags, 0644);
	if (r <= 0 || r > 0x7fffffff)
		return -1;
	return r;
}

int fcc_sys_close(long fd)
{
	return (int)__builtin_syscall(SYS_CLASS | SYS_CLOSE, fd);
}

void *fcc_sys_alloc(unsigned long n)
{
	unsigned long r = (unsigned long)__builtin_syscall(SYS_CLASS | SYS_MMAP, 0, (long)n, 3, 0x1002, -1, 0);
	if (r < 4096)
		return 0;
	return (void *)r;
}

long fcc_sys_seek(long fd, long off, int whence)
{
	long r = __builtin_syscall(SYS_CLASS | 199, fd, off, whence);
	return (r < 0 || r > 0x7fffffffffffL) ? -1 : r;
}

int fcc_sys_remove(const char *path)
{
	return __builtin_syscall(SYS_CLASS | 10, (long)path) == 0 ? 0 : -1;
}

long fcc_sys_time_ns(void)
{
	long tv[2];
	if (__builtin_syscall(SYS_CLASS | 116, (long)tv, 0, 0) < 0)
		return 0;
	return tv[0] * 1000000000L + tv[1] * 1000L;
}

void fcc_sys_exit(int status)
{
	__builtin_syscall(SYS_CLASS | SYS_EXIT, status);
	for (;;)
		__builtin_trap();
}

#elif defined(_WIN32)

__import_dll("kernel32.dll") void *GetStdHandle(unsigned which);
__import_dll("kernel32.dll") int WriteFile(void *h, const void *buf, unsigned n, unsigned *written, void *ov);
__import_dll("kernel32.dll") int ReadFile(void *h, void *buf, unsigned n, unsigned *read, void *ov);
__import_dll("kernel32.dll") void *CreateFileA(const char *path, unsigned access, unsigned share, void *sa, unsigned disp, unsigned attrs, void *tmpl);
__import_dll("kernel32.dll") int CloseHandle(void *h);
__import_dll("kernel32.dll") void *VirtualAlloc(void *addr, unsigned long size, unsigned type, unsigned prot);
__import_dll("kernel32.dll") void ExitProcess(unsigned code);
__import_dll("kernel32.dll") int SetFilePointerEx(void *h, long off, long *newpos, unsigned whence);
__import_dll("kernel32.dll") int DeleteFileA(const char *path);
__import_dll("kernel32.dll") void GetSystemTimeAsFileTime(unsigned long *ft);
__import_dll("kernel32.dll") unsigned GetEnvironmentVariableA(const char *name, char *buf, unsigned size);

static void *handle_of(long fd)
{
	if (fd == 0)
		return GetStdHandle((unsigned)-10);
	if (fd == 1)
		return GetStdHandle((unsigned)-11);
	if (fd == 2)
		return GetStdHandle((unsigned)-12);
	return (void *)fd;
}

long fcc_sys_write(long fd, const void *buf, unsigned long n)
{
	unsigned written = 0;
	if (!WriteFile(handle_of(fd), buf, (unsigned)n, &written, 0))
		return -1;
	return (long)written;
}

long fcc_sys_read(long fd, void *buf, unsigned long n)
{
	unsigned got = 0;
	if (!ReadFile(handle_of(fd), buf, (unsigned)n, &got, 0))
		return -1;
	return (long)got;
}

long fcc_sys_open(const char *path, int mode)
{
	unsigned access = 0x80000000; /* GENERIC_READ */
	unsigned disp = 3;            /* OPEN_EXISTING */
	void *h;
	if (mode == 1) {
		access = 0x40000000; /* GENERIC_WRITE */
		disp = 2;            /* CREATE_ALWAYS */
	} else if (mode == 2) {
		access = 0x40000000;
		disp = 4; /* OPEN_ALWAYS */
	}
	h = CreateFileA(path, access, 3, 0, disp, 0x80, 0);
	if ((long)h == -1)
		return -1;
	return (long)h;
}

int fcc_sys_close(long fd)
{
	return CloseHandle((void *)fd) ? 0 : -1;
}

void *fcc_sys_alloc(unsigned long n)
{
	return VirtualAlloc(0, n, 0x3000, 4);
}

long fcc_sys_seek(long fd, long off, int whence)
{
	long pos = 0;
	if (!SetFilePointerEx(handle_of(fd), off, &pos, (unsigned)whence))
		return -1;
	return pos;
}

int fcc_sys_remove(const char *path)
{
	return DeleteFileA(path) ? 0 : -1;
}

long fcc_sys_time_ns(void)
{
	unsigned long ft = 0;
	GetSystemTimeAsFileTime(&ft);
	/* 100 ns ticks since 1601 -> ns since 1970 */
	return ((long)ft - 116444736000000000L) * 100L;
}

void fcc_sys_exit(int status)
{
	ExitProcess((unsigned)status);
	for (;;)
		__builtin_trap();
}

#else
#error "unsupported target operating system"
#endif

/* ---- environment ---- */

#if defined(_WIN32)
static char envbuf[4096];

char *fcc_sys_getenv(const char *name)
{
	unsigned n = GetEnvironmentVariableA(name, envbuf, sizeof envbuf);
	if (n == 0 || n >= sizeof envbuf)
		return 0;
	return envbuf;
}
#else
char **__fcc_environ;

char *fcc_sys_getenv(const char *name)
{
	char **e;
	unsigned long n = 0;
	if (!__fcc_environ)
		return 0;
	while (name[n])
		n++;
	for (e = __fcc_environ; *e; e++) {
		unsigned long i = 0;
		while (i < n && (*e)[i] == name[i])
			i++;
		if (i == n && (*e)[n] == '=')
			return *e + n + 1;
	}
	return 0;
}
#endif
