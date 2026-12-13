#include <time.h>
#include <fcc_sys.h>

time_t time(time_t *t)
{
	time_t v = fcc_sys_time_ns() / 1000000000L;
	if (t)
		*t = v;
	return v;
}

clock_t clock(void)
{
	static long start;
	long now = fcc_sys_time_ns();
	if (!start)
		start = now;
	return (now - start) / 1000L;
}

double difftime(time_t a, time_t b)
{
	return (double)(a - b);
}

static int is_leap(long y)
{
	return (y % 4 == 0 && y % 100 != 0) || y % 400 == 0;
}

static const int month_days[12] = { 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31 };

struct tm *gmtime(const time_t *tp)
{
	static struct tm tm;
	long t = *tp;
	long days = t / 86400;
	long rem = t % 86400;
	long y = 1970;
	int m;
	if (rem < 0) {
		rem += 86400;
		days--;
	}
	tm.tm_hour = (int)(rem / 3600);
	tm.tm_min = (int)(rem % 3600 / 60);
	tm.tm_sec = (int)(rem % 60);
	tm.tm_wday = (int)((days % 7 + 11) % 7);
	while (days < 0) {
		y--;
		days += is_leap(y) ? 366 : 365;
	}
	while (days >= (is_leap(y) ? 366 : 365)) {
		days -= is_leap(y) ? 366 : 365;
		y++;
	}
	tm.tm_year = (int)(y - 1900);
	tm.tm_yday = (int)days;
	for (m = 0; m < 12; m++) {
		int d = month_days[m] + (m == 1 && is_leap(y));
		if (days < d)
			break;
		days -= d;
	}
	tm.tm_mon = m;
	tm.tm_mday = (int)days + 1;
	tm.tm_isdst = 0;
	return &tm;
}

time_t mktime(struct tm *tm)
{
	long y = tm->tm_year + 1900L;
	long days = 0, yy;
	int m;
	for (yy = 1970; yy < y; yy++)
		days += is_leap(yy) ? 366 : 365;
	for (yy = y; yy < 1970; yy++)
		days -= is_leap(yy) ? 366 : 365;
	for (m = 0; m < tm->tm_mon; m++)
		days += month_days[m] + (m == 1 && is_leap(y));
	days += tm->tm_mday - 1;
	return days * 86400L + tm->tm_hour * 3600L + tm->tm_min * 60L + tm->tm_sec;
}
