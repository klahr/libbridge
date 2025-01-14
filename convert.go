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
