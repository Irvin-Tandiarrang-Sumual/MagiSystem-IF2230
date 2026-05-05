CXX = g++
CXXFLAGS = -std=c++17 -Wall -Iinclude -Ilib
TARGET = magi  # Sesuaikan dengan keinginanmu, tapi spek minta magi

SRC_DIR = src
OBJ_DIR = obj

# Mencari semua file .cpp secara otomatis [cite: 784]
SRCS = $(shell find $(SRC_DIR) -name "*.cpp")
OBJS = $(patsubst $(SRC_DIR)/%.cpp, $(OBJ_DIR)/%.o, $(SRCS))

all: $(TARGET)

$(TARGET): $(OBJS)
	$(CXX) $(CXXFLAGS) -o $(TARGET) $(OBJS)

$(OBJ_DIR)/%.o: $(SRC_DIR)/%.cpp
	@mkdir -p $(dir $@)
	$(CXX) $(CXXFLAGS) -c $< -o $@

# Perintah wajib untuk asisten [cite: 129, 785]
run: $(TARGET)
	./$(TARGET)

clean:
	rm -rf $(OBJ_DIR) $(TARGET)

.PHONY: all run clean