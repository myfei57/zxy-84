package store

import "strconv"

func (s *Store) NextSeq(key string) (int64, error) {
	raw, ok := s.Get(key)
	next := int64(1)
	if ok && raw != "" {
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return 0, err
		}
		next = value + 1
	}
	if err := s.Put(key, strconv.FormatInt(next, 10)); err != nil {
		return 0, err
	}
	return next, nil
}
