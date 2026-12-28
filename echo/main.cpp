// yap-echo takes the sound that the computer plays out of what the microphone
// hears. yap-man starts it, and talks to it over its input and output:
//
//   in   256 samples of the microphone, 256 of what the computer played
//   out  256 samples of only the voice, from the strict model,
//        256 of only the voice, from the gentle model
//
// The strict model lets nothing else through, but damages the voice, so it is for
// telling whether someone talks. The gentle one is for hearing what they say.
// Samples are 16-bit, mono, 16,000 a second. Each answer is for the piece just read.
#include <cstdint>
#include <cstdio>
#include <cstdlib>

#include <unistd.h>

#include "localvqe_api.h"

namespace {

// kHop is how many samples the models take at a time: 16 ms.
constexpr int kHop = 256;

// load returns a model that runs on this many threads. It ends the program if
// there is a problem.
localvqe_ctx_t load(const char *path, int threads) {
    const localvqe_options_t options = localvqe_options_new();
    localvqe_options_set_model_path(options, path);
    localvqe_options_set_threads(options, threads);
    const localvqe_ctx_t model = localvqe_new_with_options(options);
    localvqe_options_free(options);
    if (model == 0 || localvqe_hop_length(model) != kHop) {
        std::fprintf(stderr, "yap-echo: cannot use %s\n", path);
        std::exit(1);
    }
    return model;
}

// clean has a model take what the computer played out of one piece of sound.
bool clean(localvqe_ctx_t model, const int16_t *heard, const int16_t *played, int16_t *voice) {
    return localvqe_process_frame_s16(model, heard, played, kHop, voice) == 0;
}

// takeOutput returns the output of this program for only the sound: LocalVQE prints
// what it is doing, which goes to where the errors go from here on.
std::FILE *takeOutput() {
    std::FILE *output = fdopen(dup(STDOUT_FILENO), "wb");
    if (output == nullptr || dup2(STDERR_FILENO, STDOUT_FILENO) < 0) {
        std::perror("yap-echo");
        std::exit(1);
    }
    return output;
}

}  // namespace

// main cleans sound until its input ends.
int main(int argc, char **argv) {
    if (argc != 3) {
        std::fprintf(stderr, "usage: yap-echo STRICT-MODEL GENTLE-MODEL\n");
        return 2;
    }
    std::FILE *const output = takeOutput();
    const char *threads = std::getenv("YAP_ECHO_THREADS");
    const localvqe_ctx_t strict = load(argv[1], threads != nullptr ? std::atoi(threads) : 2);
    const localvqe_ctx_t gentle = load(argv[2], 1);

    int16_t in[2 * kHop];
    int16_t out[2 * kHop];
    while (std::fread(in, sizeof in, 1, stdin) == 1) {
        if (!clean(strict, in, in + kHop, out) || !clean(gentle, in, in + kHop, out + kHop)) {
            return 1;
        }
        if (std::fwrite(out, sizeof out, 1, output) != 1 || std::fflush(output) != 0) {
            return 1;
        }
    }
    return 0;
}
