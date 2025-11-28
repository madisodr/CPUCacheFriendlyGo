# CPUCacheFriendlyGo
Some experiments around making golang structs cpu cache friendly. Pretty simple concept.
* Cache misses slow down code by 60x compared to l1 cache hits
* proper data structure padding can improve performance
* always measure with benchmarks, cache effects are hardware specific


Both tests uses 10000 entities. 
The first test shows ~0.10339ms per entity when using an array of structs, which is unfriendly to cacheing. 

The second shows ~0.083286ms per entity  where instead the test uses a struct of arrays.
 
That's roughly ~19.5% faster.


```
goos: darwin
goarch: arm64
pkg: cpu-cache-friendly-example
cpu: Apple M2 Pro

=== RUN   BenchmarkWorldAoS_UpdatePositions
BenchmarkWorldAoS_UpdatePositions
BenchmarkWorldAoS_UpdatePositions-12               11455            103390 ns/op               0 B/op          0 allocs/op

=== RUN   BenchmarkWorld_UpdatePositions
BenchmarkWorld_UpdatePositions
BenchmarkWorld_UpdatePositions-12                  14358             83286 ns/op               0 B/op          0 allocs/op
PASS
ok      cpu-cache-friendly-example      4.327s
```


 Idea taken from [Serge Skoredin](skoredin.pro/blog/golang/cpu-cache-friendly-go)