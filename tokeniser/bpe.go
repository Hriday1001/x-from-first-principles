package main

import (
	"fmt"
	// "sort"
)

var text = "The original BPE algorithm operates by iteratively replacing the most common contiguous sequences of characters in a target text with unused 'placeholder' bytes. The iteration ends when no sequences can be found, leaving the target text effectively compressed. Decompression can be performed by reversing this process, querying known placeholder terms against their corresponding denoted sequence, using a lookup table. In the original paper, this lookup table is encoded and stored alongside the compressed text."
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

func main(){
	freq := make(map[Pair]int)
	tokens_in := make([]int,0)
	for i:= range(text) {
		tokens_in = append(tokens_in, int(text[i]))
	}
	bpe_table := make([]Pair , 0)
	for i:=range 256 {
		bpe_table = append(bpe_table, Pair{i , -1})
	}

	for ;; {
		for p := range freq {
			delete(freq, p)
		}

		for i:=0;i<len(tokens_in)-1;i++ {
			l := tokens_in[i]
			r := tokens_in[i+1]
			p := Pair{l , r}
			freq[p] += 1
		}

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
					tokens_out = append(tokens_out, len(bpe_table) - 1)
					i+= 2
				} else {
					tokens_out = append(tokens_out, tokens_in[i])
					i+=1
				}
			}
		}

		// render_tokens(tokens_in , bpe_table)
		render_tokens(tokens_out , bpe_table)
		// print("\nTokens in : ", len(tokens_in))
		// print("\nTokens out : ", len(tokens_out))

		tokens_in = tokens_out
	}
}