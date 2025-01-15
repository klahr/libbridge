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

	Game_PlayCard(&g, CARD_2CLUBS);
	Game_PlayCard(&g, CARD_4CLUBS);
	Game_PlayCard(&g, CARD_7CLUBS);
	Game_PlayCard(&g, CARD_TCLUBS);
	Game_PlayCard(&g, CARD_4DIAMONDS);
	Game_PlayCard(&g, CARD_6DIAMONDS);
	Game_PlayCard(&g, CARD_8DIAMONDS);

	char buffer[1024];
	Game_GetState(&g, buffer, 1024);
	printf("%s\n", buffer);
	return 0;
}
