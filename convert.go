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

func ToSuit(s int) string {
	switch s {
	case 1:
		return "C"
	case 2:
		return "D"
	case 3:
		return "H"
	case 4:
		return "S"
	}
	return "-"
}

func FromSuit(s string) int {
	switch s {
	case "C":
		return 0
	case "D":
		return 1
	case "H":
		return 2
	case "S":
		return 3
	}
	return -1
}

func ToVulnerable(s int) string {
	switch s {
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

func ToCard(c int) string {
	switch c {
	case 1:
		return "AC"
	case 2:
		return "2C"
	case 3:
		return "3C"
	case 4:
		return "4C"
	case 5:
		return "5C"
	case 6:
		return "6C"
	case 7:
		return "7C"
	case 8:
		return "8C"
	case 9:
		return "9C"
	case 10:
		return "TC"
	case 11:
		return "JC"
	case 12:
		return "QC"
	case 13:
		return "KC"
	case 14:
		return "AD"
	case 15:
		return "2D"
	case 16:
		return "3D"
	case 17:
		return "4D"
	case 18:
		return "5D"
	case 19:
		return "6D"
	case 20:
		return "7D"
	case 21:
		return "8D"
	case 22:
		return "9D"
	case 23:
		return "TD"
	case 24:
		return "JD"
	case 25:
		return "QD"
	case 26:
		return "KD"
	case 27:
		return "AH"
	case 28:
		return "2H"
	case 29:
		return "3H"
	case 30:
		return "4H"
	case 31:
		return "5H"
	case 32:
		return "6H"
	case 33:
		return "7H"
	case 34:
		return "8H"
	case 35:
		return "9H"
	case 36:
		return "TH"
	case 37:
		return "JH"
	case 38:
		return "QH"
	case 39:
		return "KH"
	case 40:
		return "AS"
	case 41:
		return "2S"
	case 42:
		return "3S"
	case 43:
		return "4S"
	case 44:
		return "5S"
	case 45:
		return "6S"
	case 46:
		return "7S"
	case 47:
		return "8S"
	case 48:
		return "9S"
	case 49:
		return "TS"
	case 50:
		return "JS"
	case 51:
		return "QS"
	case 52:
		return "KS"
	}
	return "-"
}

func FromCard(c string) int {
	switch c {
	case "AC":
		return 1
	case "2C":
		return 2
	case "3C":
		return 3
	case "4C":
		return 4
	case "5C":
		return 5
	case "6C":
		return 6
	case "7C":
		return 7
	case "8C":
		return 8
	case "9C":
		return 9
	case "TC":
		return 10
	case "JC":
		return 11
	case "QC":
		return 12
	case "KC":
		return 13
	case "AD":
		return 14
	case "2D":
		return 15
	case "3D":
		return 16
	case "4D":
		return 17
	case "5D":
		return 18
	case "6D":
		return 19
	case "7D":
		return 20
	case "8D":
		return 21
	case "9D":
		return 22
	case "TD":
		return 23
	case "JD":
		return 24
	case "QD":
		return 25
	case "KD":
		return 26
	case "AH":
		return 27
	case "2H":
		return 28
	case "3H":
		return 29
	case "4H":
		return 30
	case "5H":
		return 31
	case "6H":
		return 32
	case "7H":
		return 33
	case "8H":
		return 34
	case "9H":
		return 35
	case "TH":
		return 36
	case "JH":
		return 37
	case "QH":
		return 38
	case "KH":
		return 39
	case "AS":
		return 40
	case "2S":
		return 41
	case "3S":
		return 42
	case "4S":
		return 43
	case "5S":
		return 44
	case "6S":
		return 45
	case "7S":
		return 46
	case "8S":
		return 47
	case "9S":
		return 48
	case "TS":
		return 49
	case "JS":
		return 50
	case "QS":
		return 51
	case "KS":
		return 52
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
		return "1C"
	case 5:
		return "1D"
	case 6:
		return "1H"
	case 7:
		return "1S"
	case 8:
		return "1NT"
	case 9:
		return "2C"
	case 10:
		return "2D"
	case 11:
		return "2H"
	case 12:
		return "2S"
	case 13:
		return "2NT"
	case 14:
		return "3C"
	case 15:
		return "3D"
	case 16:
		return "3H"
	case 17:
		return "3S"
	case 18:
		return "3NT"
	case 19:
		return "4C"
	case 20:
		return "4D"
	case 21:
		return "4H"
	case 22:
		return "4S"
	case 23:
		return "4NT"
	case 24:
		return "5C"
	case 25:
		return "5D"
	case 26:
		return "5H"
	case 27:
		return "5S"
	case 28:
		return "5NT"
	case 29:
		return "6C"
	case 30:
		return "6D"
	case 31:
		return "6H"
	case 32:
		return "6S"
	case 33:
		return "6NT"
	case 34:
		return "7C"
	case 35:
		return "7D"
	case 36:
		return "7H"
	case 37:
		return "7S"
	case 38:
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
	case "1C":
		return 4
	case "1D":
		return 5
	case "1H":
		return 6
	case "1S":
		return 7
	case "1NT":
		return 8
	case "2C":
		return 9
	case "2D":
		return 10
	case "2H":
		return 11
	case "2S":
		return 12
	case "2NT":
		return 13
	case "3C":
		return 14
	case "3D":
		return 15
	case "3H":
		return 16
	case "3S":
		return 17
	case "3NT":
		return 18
	case "4C":
		return 19
	case "4D":
		return 20
	case "4H":
		return 21
	case "4S":
		return 22
	case "4NT":
		return 23
	case "5C":
		return 24
	case "5D":
		return 25
	case "5H":
		return 26
	case "5S":
		return 27
	case "5NT":
		return 28
	case "6C":
		return 29
	case "6D":
		return 30
	case "6H":
		return 31
	case "6S":
		return 32
	case "6NT":
		return 33
	case "7C":
		return 34
	case "7D":
		return 35
	case "7H":
		return 37
	case "7S":
		return 37
	case "7NT":
		return 38
	}
	return -1
}
