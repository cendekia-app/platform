package domain

import (
	"errors"
	"fmt"
)

var ErrPassbookRange = errors.New("rentang tanggal paling lama satu tahun")

const MaxPassbookRows = 1000

var ErrPassbookRows = fmt.Errorf("terlalu banyak transaksi: %w", ErrPassbookRange)
