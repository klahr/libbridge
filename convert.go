package main

func ToDealer(s int) byte {
	switch s {
	case 0:
		return 'N'
	case 1:
		return 'E'
	case 2:
		return 'S'
	case 3:
		return 'W'
	}
	return 0
}

func FromDealer(s byte) int {
	switch s {
	case 'N':
		return 0
	case 'E':
		return 1
	case 'S':
		return 2
	case 'W':
		return 3
	}
	return -1
}

func ToVulnerable(s int) string {
	switch s {
	case 0:
		return "-"
	case 1:
		return "NS"
	case 2:
		return "EW"
	case 3:
		return "All"
	}
	return "-"
}

func FromVulnerable(s string) int {
	switch s {
	case "-":
		return 0
	case "NS":
		return 1
	case "EW":
		return 2
	case "All":
		return 3
	}
	return 0
}

func ToSuit(s int) byte {
	switch s {
	case 0:
		return 'C'
	case 1:
		return 'D'
	case 2:
		return 'H'
	case 3:
		return 'S'
	}
	return 0
}

func FromSuit(s byte) int {
	switch s {
	case 'C':
		return 0
	case 'D':
		return 1
	case 'H':
		return 2
	case 'S':
		return 3
	}
	return -1
}

func ToRank(r int) byte {
	switch r {
	case 1:
		return 'A'
	case 2:
		return '2'
	case 3:
		return '3'
	case 4:
		return '4'
	case 5:
		return '5'
	case 6:
		return '6'
	case 7:
		return '7'
	case 8:
		return '8'
	case 9:
		return '9'
	case 10:
		return 'T'
	case 11:
		return 'J'
	case 12:
		return 'Q'
	case 13:
		return 'K'
	}
	return 0
}

func FromRank(r byte) int {
	switch r {
	case 'A':
		return 1
	case '2':
		return 2
	case '3':
		return 3
	case '4':
		return 4
	case '5':
		return 5
	case '6':
		return 6
	case '7':
		return 7
	case '8':
		return 8
	case '9':
		return 9
	case 'T':
		return 10
	case 'J':
		return 11
	case 'Q':
		return 12
	case 'K':
		return 13
	}
	return -1
}

func ToBid(b int) string {
	switch b {
	case 0:
		return "-"
	case 1:
		return "Pass"
	case 2:
		return "X"
	case 3:
		return "XX"
	case 4:
		return "2C"
	case 5:
		return "2D"
	case 6:
		return "2H"
	case 7:
		return "2S"
	case 8:
		return "2NT"
	case 9:
		return "3C"
	case 10:
		return "3D"
	case 11:
		return "3H"
	case 12:
		return "3S"
	case 13:
		return "3NT"
	case 14:
		return "4C"
	case 15:
		return "4D"
	case 16:
		return "4H"
	case 17:
		return "4S"
	case 18:
		return "4NT"
	case 19:
		return "5C"
	case 20:
		return "5D"
	case 21:
		return "5H"
	case 22:
		return "5S"
	case 23:
		return "5NT"
	case 24:
		return "6C"
	case 25:
		return "6D"
	case 26:
		return "6H"
	case 27:
		return "6S"
	case 28:
		return "6NT"
	case 29:
		return "7C"
	case 30:
		return "7D"
	case 31:
		return "7H"
	case 32:
		return "7S"
	case 33:
		return "7NT"
	}
	return "-"
}

func FromBid(b string) int {
	switch b {
	case "-":
		return 0
	case "Pass":
		return 1
	case "X":
		return 2
	case "XX":
		return 3
	case "2C":
		return 4
	case "2D":
		return 5
	case "2H":
		return 6
	case "2S":
		return 7
	case "2NT":
		return 8
	case "3C":
		return 9
	case "3D":
		return 10
	case "3H":
		return 11
	case "3S":
		return 12
	case "3NT":
		return 13
	case "4C":
		return 14
	case "4D":
		return 15
	case "4H":
		return 16
	case "4S":
		return 17
	case "4NT":
		return 18
	case "5C":
		return 19
	case "5D":
		return 20
	case "5H":
		return 21
	case "5S":
		return 22
	case "5NT":
		return 23
	case "6C":
		return 24
	case "6D":
		return 25
	case "6H":
		return 26
	case "6S":
		return 27
	case "6NT":
		return 28
	case "7C":
		return 29
	case "7D":
		return 30
	case "7H":
		return 31
	case "7S":
		return 32
	case "7NT":
		return 33
	}
	return -1
}
