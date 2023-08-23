package benchmark

import "testing"

func BenchmarkReadBioIOSetA(b *testing.B) {
	for i := 0; i < b.N; i++ {
		readBioIO(smallSetA)
	}
}

func BenchmarkReadFastxSetA(b *testing.B) {
	for i := 0; i < b.N; i++ {
		readFastx(smallSetA)
	}
}

func BenchmarkReadBioIOSetB(b *testing.B) {
	for i := 0; i < b.N; i++ {
		readBioIO(smallSetB)
	}
}

func BenchmarkReadFastxSetB(b *testing.B) {
	for i := 0; i < b.N; i++ {
		readFastx(smallSetB)
	}
}
