add_library(codef1x_bridge STATIC codef1x_bridge.cpp)

target_include_directories(codef1x_bridge PUBLIC ${CMAKE_CURRENT_SOURCE_DIR})
target_compile_features(codef1x_bridge PUBLIC cxx_std_17)

if (WIN32)
    target_link_libraries(codef1x_bridge PUBLIC kernel32)
else ()
    target_link_libraries(codef1x_bridge PUBLIC ${CMAKE_DL_LIBS})
endif ()
