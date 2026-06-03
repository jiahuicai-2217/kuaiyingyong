package array

func IndexOfString(arr []string, target string) int {
	for index, str := range arr {
		if str == target {
			return index
		}
	}
	return -1
}
