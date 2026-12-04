type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	if len(strs) == 0  {
		return ""
	}
	metadata := "<metadata>"
	for i, s := range strs {
		metadata += strconv.Itoa(len(s))

		if i < len(strs)-1 {
			metadata += "+"
		}
	}
	metadata += "</metadata>"

	return metadata + strings.Join(strs, "")
}

func (s *Solution) Decode(encoded string) []string {
	if encoded == "" {
		return []string{}
	}
	start := strings.Index(encoded, "<metadata>")
	end := strings.Index(encoded, "</metadata>")

	metadata := encoded[start+len("<metadata>"):end]
	content := encoded[end+len("</metadata>"):]

	strsData := make([]int, 0)
	for _, l := range strings.Split(metadata, "+") {
		i, _ := strconv.Atoi(l)
		strsData = append(strsData, i)
	}

	var output []string
	var left int
	for _, l := range strsData {
		output = append(output, content[left:left+l])
		left = left + l
	}

	return output
}
