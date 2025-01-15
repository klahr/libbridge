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
