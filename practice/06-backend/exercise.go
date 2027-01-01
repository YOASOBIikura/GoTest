package backend

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type Order struct {
	UserID   int `json:"user_id"`
	Quantity int `json:"quantity"`
}

func DecodeOrder(r io.Reader) (Order, error) {
	// TODO: 读取一个 JSON 对象并校验订单字段。
	decoder := json.NewDecoder(r)
	var order Order
	if err := decoder.Decode(&order); err != nil {
		return Order{}, err
	}
	if order.UserID <= 0 || order.Quantity < 1 || order.Quantity > 100 {
		return Order{}, errors.New("数据不符")
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return Order{}, errors.New("空对象")
		}
		return Order{}, err
	}
	return order, nil
}

func CreateOrder(w http.ResponseWriter, r *http.Request) {
	// TODO: 检查方法，调用 DecodeOrder，写入响应头、状态码和 JSON。
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "method not allowed",
		})
		return
	}
	order, err := DecodeOrder(r.Body)
	if err != nil {
		if order == (Order{}) {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "invalid order",
			})
		} else {
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "method not allowed",
			})
		}
	} else {
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(order)
	}

}

func Solve(in io.Reader, out io.Writer) {
	// TODO: 按用户首次出现的顺序输出总件数。
	var n int
	fmt.Fscan(in, &n)

	res := make(map[int]int)
	var array []int
	for i := 0; i < n; i++ {
		var id, quantity int
		fmt.Fscan(in, &id, &quantity)
		if _, ok := res[id]; ok {
			res[id] += quantity
		} else {
			array = append(array, id)
			res[id] = quantity
		}
	}
	for _, id := range array {
		fmt.Fprintln(out, id, res[id])
	}
}
