#include <stdlib.h>

extern int main(int argc, char **argv);

#if defined(_WIN32)
__import_dll("kernel32.dll") char *GetCommandLineA(void);

#define MAX_ARGS 128
static char *args[MAX_ARGS + 1];
static char cmdline[8192];

/* Splits the command line using the usual Windows quoting rules. */
static int split_command_line(void)
{
	char *src = GetCommandLineA();
	char *dst = cmdline;
	int argc = 0;
	while (*src) {
		int quoted = 0;
		while (*src == ' ' || *src == '\t')
			src++;
		if (!*src)
			break;
		if (argc >= MAX_ARGS || dst >= cmdline + sizeof cmdline - 2)
			break;
		args[argc++] = dst;
		while (*src && (quoted || (*src != ' ' && *src != '\t'))) {
			int slashes = 0;
			while (*src == '\\') {
				slashes++;
				src++;
			}
			if (*src == '"') {
				while (slashes >= 2) {
					*dst++ = '\\';
					slashes -= 2;
				}
				if (slashes) {
					*dst++ = '"';
				} else {
					quoted = !quoted;
				}
				src++;
				continue;
			}
			while (slashes--)
				*dst++ = '\\';
			if (*src) {
				*dst++ = *src++;
			}
		}
		*dst++ = 0;
	}
	args[argc] = 0;
	return argc;
}

void __fcc_start(int argc, char **argv)
{
	(void)argc;
	(void)argv;
	argc = split_command_line();
	exit(main(argc, args));
}
#else
extern char **__fcc_environ;

void __fcc_start(int argc, char **argv)
{
	__fcc_environ = argv + argc + 1;
	exit(main(argc, argv));
}
#endif
