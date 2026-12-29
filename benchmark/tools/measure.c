/* measure runs one command and writes its cost to a report file.
 *
 * usage: measure <report> <output> <command> [argument ...]
 *
 * <output> receives the standard output of the command. "-" keeps the standard
 * output of this program. The report has one line: the wall time, the user CPU
 * time, and the system CPU time in microseconds, the peak resident memory in
 * kilobytes, and the wait status.
 *
 * On Linux, the peak memory of a new process starts at the memory of the
 * process that calls exec. A large parent hides the peak of a small command.
 * This program is small, so it calls exec in place of the comparison program.
 */
#define _GNU_SOURCE
#include <fcntl.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/resource.h>
#include <sys/wait.h>
#include <time.h>
#include <unistd.h>

static void fail(const char *what)
{
	perror(what);
	_exit(127);
}

static long long microseconds(struct timeval t)
{
	return t.tv_sec * 1000000LL + t.tv_usec;
}

int main(int argc, char **argv)
{
	struct timespec start, end;
	struct rusage usage;
	int status;

	if (argc < 4) {
		fputs("usage: measure <report> <output> <command> [argument ...]\n", stderr);
		return 2;
	}
	FILE *report = fopen(argv[1], "we");
	if (report == NULL)
		fail(argv[1]);

	clock_gettime(CLOCK_MONOTONIC, &start);
	pid_t child = fork();
	if (child < 0)
		fail("fork");
	if (child == 0) {
		if (strcmp(argv[2], "-") != 0) {
			int output = open(argv[2], O_WRONLY | O_CREAT | O_TRUNC | O_CLOEXEC, 0666);
			if (output < 0 || dup2(output, STDOUT_FILENO) < 0)
				fail(argv[2]);
		}
		execvp(argv[3], argv + 3);
		fail(argv[3]);
	}
	if (wait4(child, &status, 0, &usage) != child)
		fail("wait4");
	clock_gettime(CLOCK_MONOTONIC, &end);

	fprintf(report, "%lld %lld %lld %ld %d\n",
		(end.tv_sec - start.tv_sec) * 1000000LL + (end.tv_nsec - start.tv_nsec) / 1000,
		microseconds(usage.ru_utime), microseconds(usage.ru_stime), usage.ru_maxrss, status);
	if (fclose(report) != 0)
		fail(argv[1]);
	return 0;
}
