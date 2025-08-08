package lock

import (
	"6.5840/kvsrv1/rpc"
	"6.5840/kvtest1"
)

type Lock struct {
	// IKVClerk is a go interface for k/v clerks: the interface hides
	// the specific Clerk type of ck but promises that ck supports
	// Put and Get.  The tester passes the clerk in when calling
	// MakeLock().
	ck        kvtest.IKVClerk
	unique_id string
	version   rpc.Tversion
	key       string
	// You may add code here
}

// The tester calls MakeLock() and passes in a k/v clerk; your code can
// perform a Put or Get by calling lk.ck.Put() or lk.ck.Get().
//
// Use l as the key to store the "lock state" (you would have to decide
// precisely what the lock state is).
func MakeLock(ck kvtest.IKVClerk, l string) *Lock {
	lk := &Lock{ck: ck}
	lk.unique_id = kvtest.RandValue(8)
	lk.version = 0
	lk.key = l
	return lk
}

func (lk *Lock) Acquire() {
	ok := false
	for !ok {
		value, version, _ := lk.ck.Get(lk.key)
		lk.version = version
		if (value == "free") || (value == "") {
			err := lk.ck.Put(lk.key, lk.unique_id, lk.version)
			if err == rpc.OK {
				lk.version++
				return
			}
			if err == rpc.ErrMaybe {
				check_value, updated_version, _ := lk.ck.Get(lk.key)
				if check_value == lk.unique_id {
					lk.version = updated_version
					return
				}
			}
		}
	}

}

func (lk *Lock) Release() {
	ok := false
	for !ok {
		err := lk.ck.Put(lk.key, "free", lk.version)
		if err == rpc.OK {
			return
		}
		if err == rpc.ErrMaybe {
			check_value, _, _ := lk.ck.Get(lk.key)
			if check_value == "free" || check_value != lk.unique_id {
				return
			}
		}
	}

}
