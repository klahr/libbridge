#include "../include/bridge.h"
#include <stdio.h>

int main() {
	game_t g;
	Game_Init(&g, SEAT_EAST, PAIR_EW);
	Game_Bid(&g, BID_2NT);
	Game_Bid(&g, BID_3DIAMONDS);
	Game_Bid(&g, BID_PASS);
	Game_Bid(&g, BID_PASS);
	Game_Bid(&g, BID_PASS);

	char buffer[100];
	Game_GetState(&g, buffer, 100);
	printf("%s\n", buffer);
	return 0;
}
