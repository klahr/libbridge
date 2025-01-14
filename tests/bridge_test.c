#include "../include/bridge.h"
#include <stdio.h>

int main() {
	game_t g;
	Game_Init(&g, SEAT_EAST, PAIR_EW);

	for (int i = 0; i < 52; i++) {
		printf("%d %d\n", g.deck.cards[i].suit, g.deck.cards[i].rank);
	}
	char buffer[100];
	Game_GetState(&g, buffer, 100);
	printf("%s\n", buffer);
	return 0;
}
