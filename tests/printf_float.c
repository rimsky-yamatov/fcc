#include <stdio.h>
#include <stdlib.h>
int main(void) {
	double xs[] = { 0.0, 1.0, -2.5, 3.14159265358979, 100.0, 0.000123456, 123456789.125, 1e10, 2.5e-7, 0.5, 9.9999999, 1e100, 12345.6789 };
	int i;
	for (i = 0; i < (int)(sizeof xs / sizeof xs[0]); i++)
		printf("%f|%.2f|%10.3f|%-10.1f|%e|%.3E|%g|%g\n", xs[i], xs[i], xs[i], xs[i], xs[i], xs[i], xs[i], xs[i] * 1000);
	printf("%g %g %g %5.1f %+.2f %08.3f\n", 100000.0, 1e6, 1e-5, 2.25, 3.0, -3.14159);
	printf("%.0f %.0f %.0f %g\n", 0.5, 1.5, 2.5, 1.0 / 3.0);
	printf("%f %f\n", atof("3.25e2"), strtod("  -0.125xyz", 0));
	return 0;
}
