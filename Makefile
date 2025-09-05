# 컴파일러와 옵션
CXX := g++
CXXFLAGS := -Wall -std=c++17

# 소스와 타겟
SRC := vector-test1.cpp
TARGET := build/vector-test1

# 기본 규칙
all: $(TARGET)

# build 디렉토리 생성 후 컴파일
$(TARGET): $(SRC)
	@mkdir -p build
	$(CXX) $(CXXFLAGS) -o $(TARGET) $(SRC)

# 정리
clean:
	rm -rf build
