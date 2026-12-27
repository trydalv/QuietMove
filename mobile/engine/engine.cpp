// Runs an unmodified Caissa inside the app. Commands arrive as function calls
// and std::cout is redirected into a queue in place of a process pipe.
#include "engine.h"
#include "frontend/UCI.hpp"

#include <algorithm>
#include <condition_variable>
#include <cstring>
#include <iostream>
#include <memory>
#include <mutex>
#include <streambuf>
#include <string>

void InitEngine();

namespace {

class Output : public std::streambuf {
public:
    void Reset() { std::lock_guard lock(mutex); data.clear(); closed = false; }
    void Close() { std::lock_guard lock(mutex); closed = true; ready.notify_all(); }
    int Read(char* out, int capacity) {
        std::unique_lock lock(mutex);
        ready.wait(lock, [&] { return closed || !data.empty(); });
        // Discard output that arrives after cancellation.
        if (closed) return 0;
        const size_t n = std::min(data.size(), static_cast<size_t>(capacity));
        std::memcpy(out, data.data(), n);
        data.erase(0, n);
        return static_cast<int>(n);
    }

protected:
    int overflow(int c) override {
        if (c != traits_type::eof()) {
            const char value = static_cast<char>(c);
            xsputn(&value, 1);
        }
        return traits_type::not_eof(c);
    }
    std::streamsize xsputn(const char* text, std::streamsize n) override {
        std::lock_guard lock(mutex);
        if (!closed) {
            data.append(text, static_cast<size_t>(n));
            ready.notify_all();
        }
        return n;
    }

private:
    std::mutex mutex;
    std::condition_variable ready;
    std::string data;
    bool closed = true;
};

// Never destroyed: std::cout may be flushed while the app exits.
Output& output = *new Output;
std::mutex engineMutex;
std::unique_ptr<UniversalChessInterface> engine;

} // namespace

int qm_engine_open(void) {
    std::lock_guard lock(engineMutex);
    if (engine) return -1;
    output.Reset();
    static const bool once = [] {
        std::cout.rdbuf(&output);
        InitEngine();
        return true;
    }();
    (void)once;
    engine = std::make_unique<UniversalChessInterface>();
    return 0;
}

int qm_engine_send(const char* line) {
    std::lock_guard lock(engineMutex);
    if (!engine) return -1;
    engine->ExecuteCommand(line);
    return 0;
}

int qm_engine_read(char* buffer, int capacity) { return output.Read(buffer, capacity); }

void qm_engine_close(void) {
    std::lock_guard lock(engineMutex);
    output.Close();
    if (!engine) return;
    engine->ExecuteCommand("stop");
    engine.reset();
}
