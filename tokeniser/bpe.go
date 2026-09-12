package main

import (
	"fmt"
	"os"
	"runtime"
	// "time"
	// "sort"
)

// var text = "The original BPE algorithm operates by iteratively replacing the most common contiguous sequences of characters in a target text with unused 'placeholder' bytes. The iteration ends when no sequences can be found, leaving the target text effectively compressed. Decompression can be performed by reversing this process, querying known placeholder terms against their corresponding denoted sequence, using a lookup table. In the original paper, this lookup table is encoded and stored alongside the compressed text."
// var text = "abcbcd"
type Pair struct{
	l int
	r int
}

func render_tokens(tokens []int , bpe_table []Pair){
	for i:= range(tokens){
		token := tokens[i]
		if bpe_table[token].l == token {
			fmt.Printf("%c" , token)
		}else {
			fmt.Printf("[%d]" , token)
		}
	}
	print("\n")
}

func countPairs(tokens_in []int , local_freqs chan map[Pair]int) {
	local_freq := make(map[Pair]int)
	for i:=0;i<len(tokens_in)-1;i++ {
		l := tokens_in[i]
		r := tokens_in[i+1]
		p := Pair{l , r}
		local_freq[p] += 1
	}
	local_freqs <- local_freq
}

func main(){
	// var freqTime time.Duration 
	method := os.Args[1]
	text, err := os.ReadFile("saber_tombstones.txt")
	if err != nil {
		fmt.Printf("Failed to read file: %s", err)
	}
	freq := make(map[Pair]int)
	tokens_in := make([]int,0)
	for i:= range(text) {
		tokens_in = append(tokens_in, int(text[i]))
	}
	bpe_table := make([]Pair , 0)
	for i:=range 256 {
		bpe_table = append(bpe_table, Pair{i , -1})
	}

	num_workers := runtime.GOMAXPROCS(0)
	local_freqs := make(chan map[Pair]int , num_workers)

	// currentTime := time.Now()

	if method == "concurrent" {
		chunk_len := len(tokens_in)/num_workers
		if chunk_len < 1 {
			chunk_len = 1
		}

		num_chunks := 0

		for begin:=0; begin < len(tokens_in) ; {
			end := begin + chunk_len
			if end > len(tokens_in) {
				end = len(tokens_in)
			}

			cursor_end := end + 1
			if cursor_end > len(tokens_in) {
				cursor_end = end
			}

			chunk := tokens_in[begin:cursor_end]

			go countPairs(chunk , local_freqs)

			begin = end
			num_chunks++
		}

		for range num_chunks {
			local_freq := <-local_freqs
			for p,v := range local_freq {
				freq[p] += v
			}
		}
	} else {
		for i:=0;i<len(tokens_in)-1;i++ {
			l := tokens_in[i]
			r := tokens_in[i+1]
			p := Pair{l , r}
			freq[p] += 1
		}
	}
	// freqTime += time.Since(currentTime)

	for ;; {
		// for p := range freq {
		// 	delete(freq, p)
		// }

		

		// keys := make([]Pair , 0 , len(freq))
		// for k,_ := range freq {
		// 	keys = append(keys, k)
		// }

		// sort.Slice(keys , func(i, j int) bool {return freq[keys[i]] > freq[keys[j]]})

		// for k  := range keys {
		// 	fmt.Printf("(%d,%d) => %v\n" , keys[k].l , keys[k].r , freq[keys[k]])
		// }

		var maxKey Pair
		maxValue := 0

		for key, value := range freq {
			if value > maxValue {
				maxValue = value
				maxKey = key
			}
		}

		if maxValue <= 1 {
			break
		}

		// fmt.Printf("(%d,%d) => %v\n" , maxKey.l , maxKey.r , freq[maxKey])

		bpe_table = append(bpe_table, maxKey)

		tokens_out := make([]int , 0)

		for i:=0; i<len(tokens_in) ; {
			if i + 1 >= len(tokens_in) {
				tokens_out = append(tokens_out, tokens_in[i])
				i+=1
			} else {
				l := tokens_in[i]
				r := tokens_in[i+1]
				pair := Pair{l, r}
				if pair == maxKey {
					if len(tokens_out) > 0 {
						pair.l = tokens_out[len(tokens_out)-1]
						pair.r = tokens_in[i]
						freq[pair] -= 1

						pair.r = len(bpe_table) - 1
						freq[pair] += 1
					}
					freq[maxKey] -= 1
					tokens_out = append(tokens_out, len(bpe_table) - 1)
					i+= 2

					if i < len(tokens_in) {
						pair.l = tokens_in[i-1]
						pair.r = tokens_in[i]
						freq[pair] -= 1

						pair.l = tokens_out[len(tokens_out)-1]
						freq[pair] += 1
					}
				} else {
					tokens_out = append(tokens_out, tokens_in[i])
					i+=1
				}
			}
		}

		// render_tokens(tokens_in , bpe_table)
		// render_tokens(tokens_out , bpe_table)
		// print("\nTokens in : ", len(tokens_in))
		// print("\nTokens out : ", len(tokens_out))

		tokens_in = tokens_out
	}

	// fmt.Printf("parallel time : %s" , freqTime)
}