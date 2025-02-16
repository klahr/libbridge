#include "../include/bridge.h"
#include <stdio.h>
#include <string.h>

int play() {
	game_t g;
	//Game_Init(&g, SEAT_EAST, PAIR_NONE);
	//char* state = "D E EW 6.97J3.5K6AJ.5A6 J8K7A.5T.82.T287 T54.84AQ.3.KJ493 Q923.K62.Q9T47.Q\nA 2NT 3D Pass Pass Pass\nT 2C 4C 7C TC\nT 4D 6D 8D";
	char* state = "D E EW 6.97J3.5K6AJ.5A6 J8K7A.5T.82.T287 T54.84AQ.3.KJ493 Q923.K62.Q9T47.Q";
	Game_InitWithState(&g, state);
	char buffer[1024] = {0};
	Game_GetStateJson(&g, buffer, 1024);
	printf("%s\n", buffer);

	char input[32];

	printf("Let's play Bridge! Type 'exit' to quit.\n");

	while (1) {
		printf("%d: ", Game_WhoIsPlaying(&g)); // Prompt for input

		if (fgets(input, sizeof(input), stdin) == NULL) {
			printf("error or EOF encountered. exiting\n");
			return 1;
		}

		input[strcspn(input, "\n")] = 0;

		if (strcmp(input, "exit") == 0) {
			printf("bye!\n");
			break;
		}
		if (strcmp(input, "state") == 0) {
			Game_Print(&g);
			continue;
		}

		char command[32];
		int value;
		if (sscanf(input, "%s %d", command, &value) == 2) {
			if (strcmp(command, "bid") == 0 || strcmp(command, "b") == 0) {
				int res = Game_Bid(&g, value);
				if (res != ERR_NONE) {
					printf("invalid bid (%d)\n", res);
				}
			} else if (strcmp(command, "play") == 0 || strcmp(command, "p") == 0) {
				int res = Game_PlayCard(&g, value);
				if (res != ERR_NONE) {
					printf("invalid play (%d)\n", res);
				}
			} else {
				printf("invalid command\n");
			}
			Game_Print(&g);
		} else {
			printf("invalid input format\n");
		}
	}
	return 0;
}

int main() {
	return play();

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
	printf("\n---\n%s\n", buffer);
	return 0;
}
