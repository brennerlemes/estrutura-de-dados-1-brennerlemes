package main

import "fmt"

type No struct {
	Valor   int
	Proximo *No
}

type ListaEncadeada struct {
	cabeca *No
}

func (l *ListaEncadeada) InserirFim(valor int) {
	novo := &No{Valor: valor}
	if l.cabeca == nil {
		l.cabeca = novo
		return
	}
	atual := l.cabeca
	for atual.Proximo != nil {
		atual = atual.Proximo
	}
	atual.Proximo = novo
}

func (l *ListaEncadeada) Imprimir() {
	for atual := l.cabeca; atual != nil; atual = atual.Proximo {
		fmt.Printf("%d -> ", atual.Valor)
	}
	fmt.Println("nil")
}

func (l *ListaEncadeada) bubble(crescente bool) (passadas, comparacoes, trocas int) {
	if l.cabeca == nil || l.cabeca.Proximo == nil {
		return 0, 0, 0
	}

	var limite *No

	for {
		trocou := false
		atual := l.cabeca

		for atual.Proximo != limite {
			comparacoes++
			fora := atual.Valor > atual.Proximo.Valor
			if !crescente {
				fora = atual.Valor < atual.Proximo.Valor
			}
			if fora {
				atual.Valor, atual.Proximo.Valor = atual.Proximo.Valor, atual.Valor
				trocas++
				trocou = true
			}
			atual = atual.Proximo
		}
		passadas++

		if !trocou {
			break
		}

		limite = atual
	
		if limite == l.cabeca.Proximo {
			break
		}
	}
	return passadas, comparacoes, trocas
}

func (l *ListaEncadeada) BubbleSortComMetricas() (passadas, comparacoes, trocas int) {
	return l.bubble(true)
}

func (l *ListaEncadeada) BubbleSortDecrescente() {
	l.bubble(false)
}

func novaLista(valores ...int) *ListaEncadeada {
	l := &ListaEncadeada{}
	for _, v := range valores {
		l.InserirFim(v)
	}
	return l
}

func testar(titulo string, l *ListaEncadeada) {
	fmt.Println("---", titulo, "---")
	fmt.Print("Antes:  ")
	l.Imprimir()
	p, c, t := l.BubbleSortComMetricas()
	fmt.Print("Depois: ")
	l.Imprimir()
	fmt.Printf("Passadas: %d | Comparacoes: %d | Trocas: %d\n\n", p, c, t)
}

func main() {
	testar("Ordem inversa (pior caso)", novaLista(50, 40, 30, 20, 10))
	testar("Ja ordenada (melhor caso)", novaLista(10, 20, 30, 40, 50))
	testar("Lista vazia", novaLista())
	testar("Um elemento", novaLista(42))
	testar("Rastreio da Parte A", novaLista(35, 12, 48, 7, 21))

	fmt.Println("--- Ordem decrescente ---")
	l := novaLista(35, 12, 48, 7, 21)
	fmt.Print("Antes:  ")
	l.Imprimir()
	l.BubbleSortDecrescente()
	fmt.Print("Depois: ")
	l.Imprimir()
}
