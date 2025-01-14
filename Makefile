LIB_DIR    := lib
INCLUDE_DIR:= include

LIB_NAME       := libbridge.so
ORG_HEADER_NAME:= libbridge.h
HEADER_NAME    := bridge.h

GO_SRC:= bridge.go

all: $(LIB_DIR)/$(LIB_NAME) $(INCLUDE_DIR)/$(HEADER_NAME)

.PHONY: all
$(LIB_DIR)/$(LIB_NAME) $(INCLUDE_DIR)/$(HEADER_NAME): $(GO_SRC)
	go build -buildmode=c-shared -o $(LIB_NAME) $(GO_SRC)
	@mkdir -p $(LIB_DIR) $(INCLUDE_DIR)
	@mv $(LIB_NAME) $(LIB_DIR)/
	@mv $(ORG_HEADER_NAME) $(INCLUDE_DIR)/$(HEADER_NAME)

clean:
	@rm -rf $(LIB_DIR) $(INCLUDE_DIR)
	@rm -f $(LIB_NAME) $(HEADER_NAME)

.PHONY: clean
