package internal

// todo 定义泛型接口 get
type Getter[T any] interface {
	MyGet() T
}

// todo 定义一个泛型结构体 Box，包含一个字段 Value，类型为 T，并实现 Getter 接口
type Box[T any] struct {
	Value T
}

// todo 构造函数
func NewBox[T any](value T) Getter[T] {
	//todo 返回接口
	return Box[T]{Value: value}
}

func (b Box[T]) MyGet() T {
	return b.Value
}
