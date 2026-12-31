package handler

// convertSlice は スライスの要素をすべてfnで変換する。生成したhandlerから使う。
//
//nolint:unused // messageの一覧を持つAPIがなければ、使われない
func convertSlice[From, To any](from []From, fn func(From) To) []To {
	if from == nil {
		return nil
	}
	to := make([]To, 0, len(from))
	for _, v := range from {
		to = append(to, fn(v))
	}
	return to
}
