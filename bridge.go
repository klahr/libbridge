package main

/*
typedef enum {
	ERR_NONE = 0,
	ERR_INVALID_BID,
	ERR_INVALID_CARD
}err_t;

typedef enum {
	SUIT_NONE = 0,
	SUIT_CLUBS,
	SUIT_DIAMONDS,
	SUIT_HEARTS,
	SUIT_SPADES
}suit_t;

typedef enum {
	RANK_NONE = 0,
	RANK_ACE,
	RANK_TWO,
	RANK_THREE,
	RANK_FOUR,
	RANK_FIVE,
	RANK_SIX,
	RANK_SEVEN,
	RANK_EIGHT,
	RANK_NINE,
	RANK_TEN,
	RANK_JACK,
	RANK_QUEEN,
	RANK_KING
}rank_t;

typedef struct {
	suit_t suit;
	rank_t rank;
}card_t;

typedef struct {
	card_t cards[52];
}deck_t;

typedef enum {
	BID_NONE = 0,
	BID_PASS,
	BID_DOUBLE,
	BID_REDOUBLE,
	BID_2CLUBS,
	BID_2DIAMONDS,
	BID_2HEARTS,
	BID_2SPADES,
	BID_2NT,
	BID_3CLUBS,
	BID_3DIAMONDS,
	BID_3HEARTS,
	BID_3SPADES,
	BID_3NT,
	BID_4CLUBS,
	BID_4DIAMONDS,
	BID_4HEARTS,
	BID_4SPADES,
	BID_4NT,
	BID_5CLUBS,
	BID_5DIAMONDS,
	BID_5HEARTS,
	BID_5SPADES,
	BID_5NT,
	BID_6CLUBS,
	BID_6DIAMONDS,
	BID_6HEARTS,
	BID_6SPADES,
	BID_6NT,
	BID_7CLUBS,
	BID_7DIAMONDS,
	BID_7HEARTS,
	BID_7SPADES,
	BID_7NT
}bid_t;

typedef struct {
	bid_t bids[38];
}auction_t;

typedef enum {
	SEAT_NORTH = 0,
	SEAT_EAST,
	SEAT_SOUTH,
	SEAT_WEST
}seat_t;

typedef enum {
	PAIR_NONE = 0,
	PAIR_NS,
	PAIR_EW,
	PAIR_BOTH
}pair_t;

typedef struct {
	card_t hand[13];
}player_t;

typedef struct {
	card_t cards[4];
}trick_t;

typedef struct {
	deck_t deck;
	seat_t dealer;
	pair_t vulnerable;
	player_t players[4];
	auction_t auction;
	trick_t tricks[13];
} game_t;

typedef struct {
}log_t;

// Log example
// Deal    : D N EW J86.AJT7.AKQJ.AT 35.K45.5432.9876 9.Q9863.T98.5432 K742.AJ2.76.KQJ
// Auction : A 2c 2nt - - -
// Trick   : T 2c 3c 4c 5c
// Trick   : T 5d 6d jd kd

*/
import "C"
import (
	"fmt"
	"strings"
	"unsafe"
)

func Deck_Init(d *C.deck_t, shuffle bool) {
	suits := []C.suit_t{C.SUIT_CLUBS, C.SUIT_DIAMONDS, C.SUIT_HEARTS, C.SUIT_SPADES}
	ranks := []C.rank_t{C.RANK_ACE, C.RANK_TWO, C.RANK_THREE, C.RANK_FOUR, C.RANK_FIVE, C.RANK_SIX, C.RANK_SEVEN, C.RANK_EIGHT, C.RANK_NINE, C.RANK_TEN, C.RANK_JACK, C.RANK_QUEEN, C.RANK_KING}

	var index C.int = 0

	for _, s := range suits {
		for _, r := range ranks {
			d.cards[index].suit = s
			d.cards[index].rank = r
			index++
		}
	}

	if shuffle {
		Shuffle(d.cards[:])
	}
}

//export Game_Init
func Game_Init(g *C.game_t, dealer C.seat_t, vulnerable C.pair_t) {
	g.dealer = dealer
	g.vulnerable = vulnerable
	Deck_Init(&g.deck, true)
	for i := 0; i < 4; i++ {
		for j := 0; j < 13; j++ {
			g.players[i].hand[j] = g.deck.cards[i*13+j]
		}
	}
	for i := 0; i < 38; i++ {
		g.auction.bids[i] = C.BID_NONE
	}
	for i := 0; i < 13; i++ {
		for j := 0; j < 4; j++ {
			g.tricks[i].cards[j] = C.card_t{C.SUIT_NONE, C.RANK_NONE}
		}
	}
}

//export Game_Bid
func Game_Bid(g *C.game_t, b C.bid_t) C.err_t {
	if b < C.BID_NONE || b > C.BID_7NT {
		return C.ERR_INVALID_BID
	}

	for i := 0; i < 38; i++ {
		if g.auction.bids[i] == C.BID_NONE {
			if b >= C.BID_2CLUBS {
				if i > 0 {
					if b > g.auction.bids[i-1] {
						g.auction.bids[i] = b
						break
					}
				} else {
					if b > C.BID_PASS && b < C.BID_2CLUBS {
						return C.ERR_INVALID_BID
					}
					g.auction.bids[i] = b
					break
				}
			} else {
				g.auction.bids[i] = b
				break
			}
		}
	}
	return C.ERR_NONE
}

//export Game_PlayCard
func Game_PlayCard(g *C.game_t, c C.card_t) C.err_t {
	for i := 0; i < 13; i++ {
		for j := 0; j < 4; j++ {
			if g.tricks[i].cards[j].suit == C.SUIT_NONE {
				g.tricks[i].cards[j] = c
				return C.ERR_NONE
			}
		}
	}
	return C.ERR_INVALID_CARD
}

//export Game_GetState
func Game_GetState(g *C.game_t, buffer *C.char, size C.int) C.int {
	var sb strings.Builder
	sb.WriteString("D ")
	sb.WriteByte(ToDealer(int(g.dealer)))
	sb.WriteString(" " + ToVulnerable(int(g.vulnerable)))

	for i := 0; i < 4; i++ {
		clubs := ""
		diamonds := ""
		hearts := ""
		spades := ""
		for j := 0; j < 13; j++ {
			switch int(g.players[i].hand[j].suit) {
			case int(C.SUIT_CLUBS):
				clubs += string(ToRank(int(g.players[i].hand[j].rank)))
			case int(C.SUIT_DIAMONDS):
				diamonds += string(ToRank(int(g.players[i].hand[j].rank)))
			case int(C.SUIT_HEARTS):
				hearts += string(ToRank(int(g.players[i].hand[j].rank)))
			case int(C.SUIT_SPADES):
				spades += string(ToRank(int(g.players[i].hand[j].rank)))
			}
		}
		sb.WriteString(fmt.Sprintf(" %s.%s.%s.%s", clubs, diamonds, hearts, spades))
	}

	sb.WriteString("\nA")
	for i := 0; i < 38; i++ {
		if g.auction.bids[i] == C.BID_NONE {
			break
		}
		sb.WriteString(" " + ToBid(int(g.auction.bids[i])))
	}

	b := []byte(sb.String())
	maxCopy := size - 1 // Leave space for null termination
	if maxCopy < 0 {
		maxCopy = 0 // Avoid negative copy size
	}

	dst := unsafe.Slice((*byte)(unsafe.Pointer(buffer)), size)
	copy(dst[:maxCopy], b) // Copy only up to maxCopy bytes

	if size > 0 {
		dst[maxCopy] = 0 // Ensure null termination
	}

	return C.int(len(b))
}

//export Game_SetState
func Game_SetState(g *C.game_t, buffer *C.char) {
	// TODO.
}

func main() {}
