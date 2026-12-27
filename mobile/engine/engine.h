#pragma once
#ifdef __cplusplus
extern "C" {
#endif

// One in-process engine speaking UCI. Only one may be open at a time because
// Caissa writes to std::cout and keeps global search tables.

// Returns 0, or -1 when an engine is already open.
int qm_engine_open(void);
// Runs a single command line. Returns -1 when no engine is open.
int qm_engine_send(const char* line);
// Blocks for output and returns the byte count, or 0 once closed.
int qm_engine_read(char* buffer, int capacity);
// Stops any search, joins its threads and frees the engine. Safe to repeat.
void qm_engine_close(void);

#ifdef __cplusplus
}
#endif
