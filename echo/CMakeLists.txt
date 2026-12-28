# Builds yap-echo, which takes the sound that the computer plays out of what the
# microphone hears, and downloads its models. `make echo` runs this.
#
#   LocalVQE (one version of it) ─► yap-echo   a static program, like yap-man
#   its models                   ─► *.gguf, in the folder YAP_MODELS
cmake_minimum_required(VERSION 3.28)
project(yap-echo LANGUAGES C CXX)

include(FetchContent)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
if(NOT CMAKE_BUILD_TYPE)
  set(CMAKE_BUILD_TYPE Release)
endif()

# ===========================================
# LocalVQE
# ===========================================

# Its own CMake file makes ggml a set of shared libraries, so this one only uses
# its sources. The change to ggml is LocalVQE's: it needs it to be there.
FetchContent_Declare(localvqe
  GIT_REPOSITORY https://github.com/localai-org/LocalVQE.git
  GIT_TAG cf5bac96b3b1b49d6b0ca2ca2d75534785fc038c
  SOURCE_SUBDIR none
  UPDATE_DISCONNECTED ON
  PATCH_COMMAND git -C ggml/vendor/ggml apply --whitespace=nowarn ../../patches/ggml-gru.patch
)
FetchContent_MakeAvailable(localvqe)
set(vqe "${localvqe_SOURCE_DIR}/ggml")

# ===========================================
# ggml, for nearly any computer with this processor type
# ===========================================

set(BUILD_SHARED_LIBS OFF)
set(GGML_NATIVE OFF CACHE BOOL "" FORCE)
set(GGML_OPENMP OFF CACHE BOOL "" FORCE)
set(GGML_BUILD_TESTS OFF CACHE BOOL "" FORCE)
set(GGML_BUILD_EXAMPLES OFF CACHE BOOL "" FORCE)
if(CMAKE_SYSTEM_PROCESSOR STREQUAL x86_64)
  # Without these it takes twenty times as long. All processors have had them since
  # about 2013; yap-man goes without yap-echo on others.
  add_compile_options(-march=x86_64_v3)
  foreach(feature SSE42 AVX AVX2 BMI2 FMA F16C)
    set(GGML_${feature} ON CACHE BOOL "" FORCE)
  endforeach()
endif()
# These warnings are for the people who make it.
add_compile_options(-w)
add_subdirectory("${vqe}/vendor/ggml" ggml EXCLUDE_FROM_ALL)

# ===========================================
# The program
# ===========================================

add_executable(yap-echo
  main.cpp
  "${vqe}/common.cpp"
  "${vqe}/daf_frontend.cpp"
  "${vqe}/localvqe_api.cpp"
  "${vqe}/localvqe_graph.cpp"
  "${vqe}/model_hash.cpp"
)
target_include_directories(yap-echo PRIVATE "${vqe}")
target_link_libraries(yap-echo PRIVATE ggml)
target_link_options(yap-echo PRIVATE -static -s)

# ===========================================
# The models
# ===========================================

set(models https://huggingface.co/LocalAI-io/LocalVQE/resolve/29ca38495cba9d6393a92a4dd890f28dd81f758d)

# fetch_model downloads one model, unless it is there already.
function(fetch_model name sum)
  file(DOWNLOAD "${models}/${name}" "${YAP_MODELS}/${name}" EXPECTED_HASH "SHA256=${sum}" TLS_VERIFY ON)
endfunction()

set(YAP_MODELS "${CMAKE_BINARY_DIR}" CACHE PATH "Where to put the models")
fetch_model(localvqe-v1.3-4.8M-f32.gguf c4f7912485c32cfc206c536f2f050b52513f2f613fdbc616391f6b26ab1d51ec)
fetch_model(localvqe-v1.4-aec-200K-f32.gguf b6e43138588a83bfe903ab5e143b4020b91c1e1629f5a575ac5855ff0003c731)
