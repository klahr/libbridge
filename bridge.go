package main

/*
typedef enum {
	ERR_NONE = 0,
	ERR_INVALID_BID,
	ERR_INVALID_CARD,
	ERR_INVALID_STATE,
	ERR_WRONG_STATE
}err_t;

typedef enum {
	CARD_NONE = 0,
	CARD_ACLUBS,
	CARD_2CLUBS,
	CARD_3CLUBS,
	CARD_4CLUBS,
	CARD_5CLUBS,
	CARD_6CLUBS,
	CARD_7CLUBS,
	CARD_8CLUBS,
	CARD_9CLUBS,
	CARD_TCLUBS,
	CARD_JCLUBS,
	CARD_QCLUBS,
	CARD_KCLUBS,
	CARD_ADIAMONDS,
	CARD_2DIAMONDS,
	CARD_3DIAMONDS,
	CARD_4DIAMONDS,
	CARD_5DIAMONDS,
	CARD_6DIAMONDS,
	CARD_7DIAMONDS,
	CARD_8DIAMONDS,
	CARD_9DIAMONDS,
	CARD_TDIAMONDS,
	CARD_JDIAMONDS,
	CARD_QDIAMONDS,
	CARD_KDIAMONDS,
	CARD_AHEARTS,
	CARD_2HEARTS,
	CARD_3HEARTS,
	CARD_4HEARTS,
	CARD_5HEARTS,
	CARD_6HEARTS,
	CARD_7HEARTS,
	CARD_8HEARTS,
	CARD_9HEARTS,
	CARD_THEARTS,
	CARD_JHEARTS,
	CARD_QHEARTS,
	CARD_KHEARTS,
	CARD_ASPADES,
	CARD_2SPADES,
	CARD_3SPADES,
	CARD_4SPADES,
	CARD_5SPADES,
	CARD_6SPADES,
	CARD_7SPADES,
	CARD_8SPADES,
	CARD_9SPADES,
	CARD_TSPADES,
	CARD_JSPADES,
	CARD_QSPADES,
	CARD_KSPADES
}card_t;

typedef enum {
	SUIT_NONE = 0,
	SUIT_CLUBS,
	SUIT_DIAMONDS,
	SUIT_HEARTS,
	SUIT_SPADES
}suit_t;

typedef struct {
	card_t cards[52];
}deck_t;

typedef enum {
	BID_NONE = 0,
	BID_PASS,
	BID_DOUBLE,
	BID_REDOUBLE,
	BID_1CLUBS,
	BID_1DIAMONDS,
	BID_1HEARTS,
	BID_1SPADES,
	BID_1NT,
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

typedef enum {
	PHASE_AUCTION = 0,
	PHASE_PLAY,
	PHASE_DONE
}phase_t;

typedef struct {
	bid_t bid;
	int doubled;
}contract_t;

// Log example
// Deal    : D N EW J86.AJT7.AKQJ.AT 35.K45.5432.9876 9.Q9863.T98.5432 K742.AJ2.76.KQJ
// Auction : A 2c 2nt - - -
// Trick   : T 2c 3c 4c 5c
// Trick   : T 5d 6d jd kd

*/
import "C"
import (
	"encoding/json"
	"fmt"
	"strings"
	"unsafe"
)

func Game_Zero(g *C.game_t) {
	g.dealer = C.SEAT_NORTH
	g.vulnerable = C.PAIR_NONE
	for i := 0; i < 4; i++ {
		for j := 0; j < 13; j++ {
			g.players[i].hand[j] = C.CARD_NONE
		}
	}
	for i := 0; i < 38; i++ {
		g.auction.bids[i] = C.BID_NONE
	}
	for i := 0; i < 13; i++ {
		for j := 0; j < 4; j++ {
			g.tricks[i].cards[j] = C.CARD_NONE
		}
	}
}

//export Game_Print
func Game_Print(g *C.game_t) {
	fmt.Printf("Phase     : %d\n", Game_GetPhase(g))
	fmt.Printf("Dealer    : %c(%d)\n", ToDealer(int(g.dealer)), g.dealer)
	fmt.Printf("Vulnerable: %s(%d)\n", ToVulnerable(int(g.vulnerable)), g.vulnerable)
	fmt.Printf("Contract  : %s(%d)\n", ToBid(int(Game_GetContract(g).bid)), Game_GetContract(g).bid)
	fmt.Printf("Trump     : %s(%d)\n", ToSuit(int(Game_GetTrump(g))), Game_GetTrump(g))
	for i := 0; i < 4; i++ {
		fmt.Printf("Player %d  : ", i)
		for j := 0; j < 13; j++ {
			fmt.Printf("%s(%2d) ", ToCard(int(g.players[i].hand[j])), g.players[i].hand[j])
		}
		fmt.Println()
	}
	fmt.Print("Auction   : ")
	for i := 0; i < 38; i++ {
		if g.auction.bids[i] == C.BID_NONE {
			break
		}
		fmt.Printf("%s(%d) ", ToBid(int(g.auction.bids[i])), g.auction.bids[i])
	}
	fmt.Println()
trickLoop:
	for i := 0; i < 13; i++ {
		fmt.Printf("Trick %d   : ", i)
		for j := 0; j < 4; j++ {
			if g.tricks[i].cards[j] == C.CARD_NONE {
				break trickLoop
			}
			fmt.Printf("%d ", g.tricks[i].cards[j])
		}
		fmt.Println()
	}
	fmt.Println()
}

func Deck_Init(d *C.deck_t, shuffle bool) {
	for i := 0; i < 52; i++ {
		d.cards[i] = C.card_t(i + 1)
	}

	if shuffle {
		Shuffle(d.cards[:])
	}
}

//export Game_Init
func Game_Init(g *C.game_t, dealer C.seat_t, vulnerable C.pair_t) {
	Game_Zero(g)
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
			g.tricks[i].cards[j] = C.CARD_NONE
		}
	}
}

//export Game_GetContract
func Game_GetContract(g *C.game_t) C.contract_t {
	passes := 0
	doubled := 0
	for i := len(g.auction.bids) - 1; i >= 0; i-- {
		if passes == 3 {
			if g.auction.bids[i] >= C.BID_2CLUBS {
				return C.contract_t{
					bid:     C.bid_t(g.auction.bids[i]),
					doubled: C.int(doubled),
				}
			}
		}
		if g.auction.bids[i] == C.BID_NONE {
			continue
		}
		if g.auction.bids[i] == C.BID_PASS {
			passes++
		} else if g.auction.bids[i] == C.BID_DOUBLE {
			if doubled == 0 {
				doubled = 1
			}
		} else if g.auction.bids[i] == C.BID_REDOUBLE {
			doubled = 2
		}
	}
	return C.contract_t{
		bid:     C.BID_NONE,
		doubled: 0,
	}
}

//export Game_GetPhase
func Game_GetPhase(g *C.game_t) C.phase_t {
	if g.tricks[12].cards[3] != C.CARD_NONE {
		return C.PHASE_DONE
	}
	if Game_GetContract(g).bid == C.BID_NONE {
		return C.PHASE_AUCTION
	}
	return C.PHASE_PLAY
}

func Game_CardsPlayed(g *C.game_t) int {
	count := 0
countLoop:
	for t := range g.tricks {
		for c := range g.tricks[t].cards {
			if g.tricks[t].cards[c] != C.CARD_NONE {
				count++
			} else {
				break countLoop
			}
		}
	}
	return count
}

func Game_HasCard(p *C.player_t, c C.card_t) bool {
	for i := 0; i < 13; i++ {
		if p.hand[i] == c {
			return true
		}
	}
	return false
}

func Game_IsPlayed(g *C.game_t, c C.card_t) bool {
	for t := range g.tricks {
		for i := range g.tricks[t].cards {
			if g.tricks[t].cards[i] == c {
				return true
			}
		}
	}
	return false
}

func Game_CardFollowsRules(g *C.game_t, p *C.player_t, c C.card_t) bool {
	t := Game_GetCurrentTrick(g)
	trickSuit := Game_GetSuit(t.cards[0])
	playSuit := Game_GetSuit(c)
	if trickSuit == playSuit {
		return true
	}
	for i := 0; i < len(p.hand); i++ {
		hc := p.hand[i]
		if Game_GetSuit(hc) == playSuit && !Game_IsPlayed(g, hc) {
			return false
		}
	}
	return true
}

func Game_IsPlayable(g *C.game_t, p *C.player_t, c C.card_t) bool {
	return Game_HasCard(p, c) && !Game_IsPlayed(g, c) && Game_CardFollowsRules(g, p, c)
}

//export Game_GetTrump
func Game_GetTrump(g *C.game_t) C.suit_t {
	contract := Game_GetContract(g)
	if contract.bid >= C.BID_1CLUBS && contract.bid <= C.BID_7NT {
		return C.suit_t(contract.bid/5 - 1)
	}
	return C.SUIT_NONE
}

//export Game_WhoIsPlaying
func Game_WhoIsPlaying(g *C.game_t) C.seat_t {
	return C.seat_t((int(g.dealer) + Game_CardsPlayed(g)) % 4)
}

//export Game_InitWithState
func Game_InitWithState(g *C.game_t, state *C.char) C.err_t {
	Game_Zero(g)
	lines := strings.Split(C.GoString(state), "\n")

	for _, line := range lines {
		if len(line) == 0 {
			continue
		}
		switch line[0] {
		case 'D':
			deal := strings.Split(line[2:], " ")
			if len(deal) != 6 {
				return C.ERR_INVALID_STATE
			}
			g.dealer = C.seat_t(FromDealer(deal[0][0]))
			g.vulnerable = C.pair_t(FromVulnerable(deal[1]))
			for i := 0; i < 4; i++ {
				hand := strings.Split(deal[i+2], ".")
				if len(hand) != 4 {
					return C.ERR_INVALID_STATE
				}
				j := 0
				for k := 0; k < 4; k++ {
					for _, c := range hand[k] {
						switch k {
						case 0:
							g.players[i].hand[j] = C.card_t(FromCard(string(c) + "C"))
						case 1:
							g.players[i].hand[j] = C.card_t(FromCard(string(c) + "D"))
						case 2:
							g.players[i].hand[j] = C.card_t(FromCard(string(c) + "H"))
						case 3:
							g.players[i].hand[j] = C.card_t(FromCard(string(c) + "S"))
						default:
							return C.ERR_INVALID_STATE
						}
						j++
					}
				}
			}
		case 'A':
			bids := strings.Split(line[2:], " ")
			for i := 0; i < len(bids); i++ {
				g.auction.bids[i] = C.bid_t(FromBid(bids[i]))
			}
		case 'T':
			tricks := strings.Split(line[2:], " ")
			for i := 0; i < len(tricks); i++ {
			tricksLoop:
				for j := 0; j < len(g.tricks); j++ {
					for k := 0; k < 4; k++ {
						if g.tricks[j].cards[k] == C.CARD_NONE {
							g.tricks[j].cards[k] = C.card_t(FromCard(tricks[i]))
							break tricksLoop
						}
					}
				}
			}
		default:
			return C.ERR_INVALID_STATE
		}
	}
	return C.ERR_NONE
}

//export Game_Bid
func Game_Bid(g *C.game_t, b C.bid_t) C.err_t {
	if Game_GetPhase(g) != C.PHASE_AUCTION {
		return C.ERR_WRONG_STATE
	}
	if b <= C.BID_NONE || b > C.BID_7NT {
		return C.ERR_INVALID_BID
	}

	for i := 0; i < 38; i++ {
		if g.auction.bids[i] == C.BID_NONE {
			if b >= C.BID_1CLUBS {
				if i > 0 {
					if b > g.auction.bids[i-1] {
						g.auction.bids[i] = b
						break
					} else {
						return C.ERR_INVALID_BID
					}
				} else {
					if b > C.BID_PASS && b < C.BID_1CLUBS {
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
	if Game_IsPlayable(g, &g.players[int(Game_WhoIsPlaying(g))], c) {
		for i := 0; i < 13; i++ {
			for j := 0; j < 4; j++ {
				if g.tricks[i].cards[j] == C.CARD_NONE {
					g.tricks[i].cards[j] = c
					return C.ERR_NONE
				}
			}
		}
	}
	return C.ERR_INVALID_CARD
}

func Game_GetSuit(c C.card_t) C.suit_t {
	if c == C.CARD_NONE {
		return C.SUIT_NONE
	}
	if c <= C.CARD_KCLUBS {
		return C.SUIT_CLUBS
	} else if c <= C.CARD_KDIAMONDS {
		return C.SUIT_DIAMONDS
	} else if c <= C.CARD_KHEARTS {
		return C.SUIT_HEARTS
	} else if c <= C.CARD_KSPADES {
		return C.SUIT_SPADES
	}
	return C.CARD_NONE
}

func Game_GetCurrentTrick(g *C.game_t) C.trick_t {
	for i := 0; i < 13; i++ {
		for j := 0; j < 4; j++ {
			if g.tricks[i].cards[j] == C.CARD_NONE {
				return g.tricks[i]
			}
		}
	}
	return C.trick_t{}
}

//export Game_GetStateJson
func Game_GetStateJson(g *C.game_t, buffer *C.char, size C.int) C.int {
	type Player struct {
		Clubs    string `json:"clubs"`
		Diamonds string `json:"diamonds"`
		Hearts   string `json:"hearts"`
		Spades   string `json:"spades"`
	}

	type Trick struct {
		Cards []string `json:"cards"`
	}

	type State struct {
		Dealer     string   `json:"dealer"`
		Vulnerable string   `json:"vulnerable"`
		Players    []Player `json:"players"`
		Auction    []string `json:"auction"`
		Tricks     []Trick  `json:"tricks"`
	}

	s := State{
		Dealer:     string(ToDealer(int(g.dealer))),
		Vulnerable: ToVulnerable(int(g.vulnerable)),
	}

	for i := 0; i < 4; i++ {
		clubs := ""
		diamonds := ""
		hearts := ""
		spades := ""
		for j := 0; j < 13; j++ {
			c := ToCard(int(g.players[i].hand[j]))
			switch c[1] {
			case 'C':
				clubs += string(c[0])
			case 'D':
				diamonds += string(c[0])
			case 'H':
				hearts += string(c[0])
			case 'S':
				spades += string(c[0])
			}
		}
		s.Players = append(s.Players, Player{
			Clubs:    clubs,
			Diamonds: diamonds,
			Hearts:   hearts,
			Spades:   spades,
		})
	}

	for i := 0; i < 38; i++ {
		if g.auction.bids[i] == C.BID_NONE {
			break
		}
		s.Auction = append(s.Auction, ToBid(int(g.auction.bids[i])))
	}

	for i := 0; i < 13; i++ {
		trick := Trick{}
		for j := 0; j < 4; j++ {
			if g.tricks[i].cards[j] == C.CARD_NONE {
				break
			}
			trick.Cards = append(trick.Cards, ToCard(int(g.tricks[i].cards[j])))
		}
		if len(trick.Cards) == 0 {
			break
		}
		s.Tricks = append(s.Tricks, trick)
	}

	var result []byte
	if b, err := json.Marshal(s); err == nil {
		result = b
	} else {
		result = []byte(`{"error": "json.Marshal failed"}`)
	}

	maxCopy := size - 1
	if maxCopy < 0 {
		maxCopy = 0
	}

	dst := unsafe.Slice((*byte)(unsafe.Pointer(buffer)), size)
	copy(dst[:maxCopy], result)

	if size > 0 {
		dst[maxCopy] = 0
	}

	return C.int(len(result))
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
			c := ToCard(int(g.players[i].hand[j]))
			switch c[1] {
			case 'C':
				clubs += string(c[0])
			case 'D':
				diamonds += string(c[0])
			case 'H':
				hearts += string(c[0])
			case 'S':
				spades += string(c[0])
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

cardLoop:
	for i := 0; i < 13; i++ {
		sb.WriteString("\nT")
		for j := 0; j < 4; j++ {
			if g.tricks[i].cards[j] == C.CARD_NONE {
				break cardLoop
			}
			sb.WriteString(" " + ToCard(int(g.tricks[i].cards[j])))
		}
	}

	b := []byte(sb.String())
	maxCopy := size - 1
	if maxCopy < 0 {
		maxCopy = 0
	}

	dst := unsafe.Slice((*byte)(unsafe.Pointer(buffer)), size)
	copy(dst[:maxCopy], b) // Copy only up to maxCopy bytes

	if size > 0 {
		dst[maxCopy] = 0 // Ensure null termination
	}

	return C.int(len(b))
}

func main() {}
