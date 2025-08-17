package gousagi

func M(data ...any) map[string]any{
	m := make(map[string]any)
	for i := 0; i < len(data); i += 2 {
		key, ok := data[i].(string)
		if !ok {
			continue // ? abaikan kalau key bukan string
		}
		if i+1 < len(data) {
			m[key] = data[i+1]
		}
	}
	return m
}
