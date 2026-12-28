# Compiles with zig, which makes static programs for other processors too:
#
#   cmake --toolchain echo/zig.cmake -DYAP_TARGET=aarch64-linux-musl
#
# CMake wants each tool to be one program, so there is a small script for each.
set(CMAKE_SYSTEM_NAME Linux)
set(CMAKE_TRY_COMPILE_PLATFORM_VARIABLES YAP_TARGET)
string(REGEX MATCH "^[^-]+" CMAKE_SYSTEM_PROCESSOR "${YAP_TARGET}")

set(tools "${CMAKE_BINARY_DIR}/zig-${YAP_TARGET}")
foreach(tool cc c++ ar ranlib)
  set(options "")
  if(tool MATCHES "^c")
    set(options "-target ${YAP_TARGET}")
  endif()
  if(NOT EXISTS "${tools}/${tool}")
    file(WRITE "${tools}/${tool}" "#!/bin/sh\nexec zig ${tool} ${options} \"$@\"\n")
    file(CHMOD "${tools}/${tool}" PERMISSIONS OWNER_READ OWNER_WRITE OWNER_EXECUTE)
  endif()
endforeach()
set(CMAKE_C_COMPILER "${tools}/cc")
set(CMAKE_CXX_COMPILER "${tools}/c++")
set(CMAKE_AR "${tools}/ar" CACHE FILEPATH "")
set(CMAKE_RANLIB "${tools}/ranlib" CACHE FILEPATH "")
