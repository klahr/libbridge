#include "../include/bridge.h"
#include <stdio.h>

int main() {
	game_t g;
	char* state = "D E EW 6.97J3.5K6AJ.5A6 J8K7A.5T.82.T287 T54.84AQ.3.KJ493 Q923.K62.Q9T47.Q\nA 2NT 3D Pass Pass Pass\nT 2C 4C 7C TC\nT 4D 6D 8D";
	Game_InitWithState(&g, state);
	Game_Print(&g);
	/*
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
	*/

	char buffer[1024];
	Game_GetState(&g, buffer, 1024);
	printf("%s\n", buffer);
	return 0;
}
