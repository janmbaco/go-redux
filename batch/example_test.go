package batch_test

import (
	"errors"
	"fmt"
	"maps"

	"github.com/janmbaco/go-redux/v2/batch"
)

func ExampleApply_inventory() {
	type inventoryAction struct {
		item  string
		delta int
	}
	base := map[string]int{}
	actions := []inventoryAction{{"bolts", 5}, {"bolts", -2}}
	candidate, err := batch.Apply(base, actions,
		func(base map[string]int) (map[string]int, error) { return maps.Clone(base), nil },
		func(stock map[string]int, action inventoryAction) (map[string]int, error) {
			next := stock[action.item] + action.delta
			if next < 0 {
				return nil, errors.New("insufficient stock")
			}
			stock[action.item] = next
			return stock, nil
		},
		func(stock map[string]int) error {
			if stock["bolts"] > 10 {
				return errors.New("shelf capacity exceeded")
			}
			return nil
		},
	)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("base: %d, candidate: %d\n", base["bolts"], candidate["bolts"])
	// Output: base: 0, candidate: 3
}

func ExampleApply_transfers() {
	type balances [3]int
	const source, transit, destination = 0, 1, 2
	type transfer struct{ from, to, amount int }
	base := balances{10, 0, 0}
	actions := []transfer{{source, transit, 7}, {transit, destination, 5}}
	candidate, err := batch.Apply(base, actions,
		func(base balances) (balances, error) { return base, nil },
		func(state balances, action transfer) (balances, error) {
			if state[action.from] < action.amount {
				return balances{}, errors.New("insufficient funds")
			}
			state[action.from] -= action.amount
			state[action.to] += action.amount
			return state, nil
		},
		func(state balances) error {
			if state[source]+state[transit]+state[destination] != 10 {
				return errors.New("balance not conserved")
			}
			return nil
		},
	)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(base, candidate)
	// Output: [10 0 0] [3 2 5]
}
