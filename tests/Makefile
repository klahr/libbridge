CC      := gcc
CFLAGS  := -I../include -Wall -Wextra
LDFLAGS := -L../lib -lbridge

TARGET  := bridge_test

.PHONY: all clean run

all: $(TARGET)

$(TARGET): bridge_test.c
	$(CC) $(CFLAGS) -o $(TARGET) bridge_test.c $(LDFLAGS)

run: $(TARGET)
	LD_LIBRARY_PATH=../lib ./$(TARGET)

clean:
	$(RM) $(TARGET)
