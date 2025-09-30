package domain

type Money uint32

func (m Money) Int() int {
	return int(m)
}

func MoneyFromInt(i int) Money {
	return Money(i)
}
