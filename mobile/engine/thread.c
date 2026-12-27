// Apple gives secondary threads 512 KB of stack, too little to rely on for a
// deep recursive search. The build renames pthread_create in Caissa's sources
// to this function. This file must be compiled without that rename.
#include <pthread.h>

int qm_pthread_create(pthread_t* thread, const pthread_attr_t* unused, void* (*run)(void*), void* arg) {
    (void)unused;
    pthread_attr_t attr;
    int err = pthread_attr_init(&attr);
    if (err) return err;
    err = pthread_attr_setstacksize(&attr, 8 * 1024 * 1024);
    if (!err) err = pthread_create(thread, &attr, run, arg);
    pthread_attr_destroy(&attr);
    return err;
}
