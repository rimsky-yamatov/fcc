/*
 * Minimal 64-bit bare-metal program: prints a message on the first serial
 * port (COM1) and halts. It assumes the machine is already in long mode.
 *
 *   fcc -ffreestanding -Ttext 0x100000 --format=bin -e _start serial.c -o serial.bin
 *   fcc -ffreestanding -Ttext 0x100000 --format=elf -e _start serial.c -o serial.elf
 */
#include <stddef.h>
#include <string.h>

#define COM1 0x3F8

static unsigned char stack[16384];

static void serial_putc(char c)
{
	while (!(__builtin_inb(COM1 + 5) & 0x20))
		;
	__builtin_outb(COM1, (unsigned char)c);
}

static void serial_puts(const char *s)
{
	while (*s)
		serial_putc(*s++);
}

void _start(void)
{
	char msg[32];
	__builtin_setsp(stack + sizeof(stack));
	__builtin_cli();
	memcpy(msg, "hello from fcc\r\n", 17);
	serial_puts(msg);
	for (;;)
		__builtin_hlt();
}
