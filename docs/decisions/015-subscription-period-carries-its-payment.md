# 015. Assinatura: cada período é uma linha com o seu pagamento

- Status: Aceita
- Data: 2026-12-09
- Substitui a 014

## Contexto
Com a assinatura numa linha e os pagamentos em outra tabela (decisão 014), pagar uma compra exigia mudar duas linhas na mesma transação, e o gateway acabava conhecendo a regra de negócio ("pagamento pendente vira pago e a assinatura vira ativa"). A API também expunha dois IDs para a mesma compra, e o cliente precisava ler os pagamentos por outra rota para saber quanto devia. Cada uma dessas peças é um lugar a mais para errar com dinheiro.

## Decisão
- Um período da assinatura e o pagamento que o cobre são o mesmo fato: ficam na mesma linha.
- A identidade estável da assinatura, que atravessa as renovações, é o root, não a linha.
- Uma mudança que altera o que o cliente comprou abre uma assinatura nova, em vez de reescrever a antiga.

Na prática:
- **`subscriptions`:** uma linha por período, com os itens (JSONB), o valor (`amount`), a chave de compra (`checkout_key`, única), a cobrança no provedor (`external_payment_id`, única) e a data do pagamento (`paid_at`, a hora do evento do provedor). O `status` (`pending_payment`, `active`) é o do período e do seu pagamento ao mesmo tempo.
- **Itens:** cada produto aparece uma vez só na assinatura, com a lista de dias e horários de entrega dele. O `productId` identifica o item (não há ID próprio), e as entregas apontam para ele. Um mesmo produto em horários diferentes entra na lista de dias do mesmo item, nunca como outro item.
- **Chave de compra:** é um UUIDv7 gerado pelo front quando a página abre. A API só aceita chaves criadas até 6 horas antes ou depois do seu relógio. A janela não é um prazo de negócio: só mantém as chaves novas no fim do índice único, para o B-tree fazer append em vez de dividir páginas no meio.
- **`root_subscription_id`:** o primeiro período aponta para si mesmo; cada renovação é uma linha nova apontando para ele.
- **Pagar** é um update condicional da linha (pendente, com o valor certo e sem outra cobrança), sem transação. A compra é um insert só: se a chave de compra já foi usada, o índice único recusa o insert, e o caso de uso busca a assinatura que a usou (a mesma compra repetida, ou chave de outra pessoa).
- **A API** tem um ID só: o `POST /subscription` devolve o ID da assinatura, e o `POST /payment/charge` cobra esse ID. Não há rota de pagamentos.
- **Troca de produto:** a assinatura antiga fica com um status próprio (por exemplo `superseded`) e os ciclos restantes congelados; a nova nasce como uma compra. O crédito sai da conta dos ciclos congelados vezes o valor pago por ciclo; ele só é gravado se um dia houver uma regra que mude esse cálculo (como uma taxa de troca).
- **Reembolsos** continuam numa tabela própria, apontando para o período que recebeu o dinheiro: podem ser parciais, vários e chegar depois de outro período começar.

## Consequências
- Mais fácil: comprar e pagar são uma escrita cada; o gateway só grava, e a regra fica no caso de uso; o histórico de cada período fica intacto, com os itens e o preço que valiam nele.
- Mais difícil: os itens se repetem a cada renovação; achar o período vigente exige buscar pelo root; uma nova tentativa depois de uma recusa reaproveita a mesma linha.
- Aceitamos a repetição dos itens pelo volume atual (poucos produtos por compra, poucas renovações por cliente).
