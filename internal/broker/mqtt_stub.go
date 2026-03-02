//go:build ignore
// +build ignore

package broker

// 这个文件是一个占位实现并默认不编译（通过 build tag `ignore`）。
// 若你想使用这个 stub，请用 `-tags ignore` 显式包含。

// ConnectMQTTStub 是占位函数，不会与实际实现冲突。
func ConnectMQTTStub(brokerURL string) error {
    return nil
}
