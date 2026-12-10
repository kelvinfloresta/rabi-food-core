# 014. Modelo de dados da assinatura: uma assinatura por compra, itens em JSONB e pagamentos em tabela própria

- Status: Substituída pela 015
- Data: 2026-12-07

## Contexto
Pela decisão 013, uma compra reúne vários produtos numa cobrança só, renova inteira e pode ganhar cobranças novas ao longo da vida (renovações e diferenças de troca). Com uma linha por produto, a mesma cobrança se repetiria em várias linhas e a relação entre produtos e cobranças seria de muitos para muitos. Precisamos de um modelo em que cada fato fique num lugar só e em que o dinheiro tenha as garantias do banco.

## Decisão
- A assinatura é a compra, estável por toda a vida dela: a renovação acrescenta uma cobrança, não uma assinatura nova.
- O passado de uma assinatura fica num lugar só: uma alteração edita a assinatura e registra o evento no histórico, sem criar linhas novas.
- O dinheiro fica numa tabela própria, porque precisa de unicidade, chave estrangeira e busca direta.

Na prática:
- **`subscriptions`:** uma linha por compra. Os produtos ficam em `items` (JSONB), cada um com ID próprio, nome e preço da venda, descontos, agenda, ciclos, status e de quais cobranças veio o seu valor. Toda alteração trava a linha (`FOR UPDATE`) e grava o evento no `history` no mesmo UPDATE. O evento que sobrescreve um produto (troca ou renovação) guarda o item anterior inteiro, com as cobranças que o pagaram.
- **`payments`:** uma linha por cobrança, apontando para a assinatura, com o tipo (compra, renovação ou diferença de troca), o valor, o status e os reembolsos. Não guarda produtos: o que uma cobrança pagou está nos itens ou no histórico da assinatura. Os reembolsos saem da cobrança que recebeu o dinheiro.
- **`subscription_deliveries`:** guardam uma cópia dos itens que levam. Uma alteração depois do corte nunca reescreve uma entrega passada. Itens que começam na mesma hora do mesmo dia vão juntos.
- **Produtos:** exclusão lógica. Como o `product_id` dentro do JSONB não tem chave estrangeira, o nome do produto é copiado na venda.
- **`checkout_key`:** coluna de `payments` que aceita vazio (só a compra tem). A revisitar: uma tabela própria, limpa depois de 24 horas, já que a chave só importa enquanto o front repete a tentativa.

## Consequências
- Mais fácil: a compra inteira está numa linha, a renovação é só uma cobrança nova e a relação entre assinatura e cobranças é de um para muitos.
- Mais difícil: o banco não valida os itens (a validação fica nos casos de uso e nos testes); o cron abre o JSONB; mudar um produto regrava a lista inteira, e todas as alterações disputam a trava da mesma linha.
- Aceitamos esse custo pelo volume atual (poucos clientes por estabelecimento, poucos produtos por compra). Se a busca por produto ou o histórico pesarem, as saídas são uma tabela de itens, um índice ou filtro sobre os produtos, ou arquivar o histórico antigo, sem mudar a tabela de cobranças.
