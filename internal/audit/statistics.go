package audit

func (r *Recorder) Statistics() (map[string]int, error) {
	records, err := r.List("")
	if err != nil {
		return nil, err
	}
	counts := map[string]int{}
	for _, rec := range records {
		counts[rec.Module]++
	}
	return counts, nil
}
