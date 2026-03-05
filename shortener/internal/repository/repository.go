package repository

import (
	"context"
)

type Repo struct {
	data map[string]string
}

func (r *Repo) Save(ctx context.Context, code string, url string) (bool, error) {
	_, ok := r.data[code]
	if ok {
		return false, nil
	}
	r.data[code] = url

	return true, nil
}

func (r *Repo) GetByUrl(ctx context.Context, url string) (*string, bool, error) {
	for k, v := range r.data {
		if v == url {
			return &k, true, nil
		}
	}
	return nil, false, nil
}

func (r *Repo) GetByCode(ctx context.Context, code string) (*string, bool, error) {
	for k, v := range r.data {
		if k == code {
			return &v, true, nil
		}
	}

	return nil, false, nil
}

func New() *Repo {
	return &Repo{data: make(map[string]string)}
}
