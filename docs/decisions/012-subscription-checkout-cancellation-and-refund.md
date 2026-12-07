# 012. Assinatura: uma compra, cancelamento por produto e reembolso como último recurso

- Status: Aceita
- Data: 2026-12-07
- Substitui a 002

## Contexto
O negócio local só cobra um preço justo e serve comida fresca se souber, com antecedência, quanto vai produzir. É o compromisso do cliente que dá essa previsibilidade, e por isso ele paga todos os ciclos de uma vez e ganha desconto. Ao mesmo tempo, o cliente tem medo de ficar preso. A assinatura precisa ser um compromisso de verdade, com uma saída clara e sem pegadinhas. Num conflito, vale mais manter a relação com o cliente do que ter razão.

## Decisão
- O compromisso é real: o cliente paga pelo que escolheu e recebe o que escolheu.
- A saída é sempre visível: parar de renovar é fácil a qualquer momento.
- Antes de devolver dinheiro, oferecemos alternativas; o dinheiro de volta é sempre o último recurso, nunca escondido.
- Trocar de produto não tem custo para o cliente.

Na prática:
- **Uma compra, uma cobrança.** Os produtos escolhidos juntos são pagos numa única cobrança, por todos os ciclos de uma vez. Cada produto tem a própria agenda de entrega.
- **Renovação automática.** Quando o primeiro produto da compra termina, a compra renova com os mesmos ciclos, os preços e descontos vigentes, e os demais produtos ganham ciclos até a mesma data final, numa cobrança só. O cliente é avisado das condições antes de renovar e pode cancelar.
- **Cancelar sem reembolso:** a qualquer momento, da compra inteira ou de um produto. As entregas já pagas continuam; o produto só deixa de renovar.
- **Pausa:** por produto.
- **Crédito de um produto cancelado:** o valor efetivamente pago pelas entregas que faltam, com os descontos da venda. Ele estende os produtos que restam ou paga a troca por outro.
- **Troca de produto:** sem custo. O crédito do produto antigo vira entregas do novo pelo preço atual do catálogo: menos entregas se ele for mais caro, mais se for mais barato.
- **Sobra do crédito:** se faltar pouco para mais uma entrega, o estabelecimento completa até a tolerância que ele configurar. Se não completar, a tela mostra quanto será perdido e pede confirmação.
- **Alterações** (cancelar, trocar, mudar a agenda) valem a partir da primeira entrega cujo horário de corte ainda não passou.
- **Reembolso (CDC):** até 7 dias após a **primeira entrega**, devolve o valor das entregas que faltam.
- **Reembolso como último recurso:** depois dos 7 dias, o cliente ainda pode reaver o valor das entregas que faltam, depois de ver as alternativas (troca ou extensão) numa única tela, com o reembolso visível nela. Ele entende que a desistência gera prejuízo ao estabelecimento.
- **Quando o estabelecimento cancela um produto,** o cliente escolhe entre reembolso, troca ou extensão, a qualquer momento. Um produto retirado do cardápio pode continuar sendo entregue a quem já assina.
- **Substituição não é reembolso:** a interface comunica os dois separadamente.

## Consequências
- O cliente paga uma taxa de cobrança só por compra, e o estabelecimento conhece a produção de todos os ciclos.
- O reembolso de um produto é parcial, sobre a cobrança única; o crédito e o reembolso precisam do valor efetivo pago por produto, guardado na venda.
- As regras dependem da data da primeira entrega e do horário de corte de cada entrega.
- Toda alteração registra quem a fez (cliente ou estabelecimento) e quando.
- Aceitamos devolver dinheiro depois dos 7 dias para preservar a relação, ao custo de alguma previsibilidade.
