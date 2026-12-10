# 016. Cobrança: o cartão é preparado com o cliente presente, e a cobrança sai de uma fila

- Status: Aceita
- Data: 2026-12-10

## Contexto
Até aqui, a cobrança acontecia dentro da requisição do cliente: se a Stripe, a rede ou o nosso banco falhassem naquele instante, o pedido se perdia, e só o cliente clicando de novo resolvia. Uma assinatura paga depende de o cliente insistir, e quem desiste por um erro nosso é uma venda perdida. A única parte da cobrança que precisa mesmo do cliente é a autenticação do banco (3DS): o resto pode ser tentado de novo sem ele, até dar certo.

## Decisão
- O que precisa do cliente acontece com ele presente; o que não precisa, acontece sem ele, quantas vezes for necessário.
- Um pedido de cobrança aceito fica gravado antes de qualquer chamada à Stripe: nenhuma falha depois disso o perde.
- Tentar de novo nunca cobra duas vezes.

Na prática:
- **Preparar o cartão:** com um cartão novo, o `POST /payment/charge` cria e confirma um SetupIntent (`usage: off_session`), sem cobrar nada. Se o banco pedir autenticação, a resposta traz o client secret, e o cliente a conclui no navegador; o webhook `setup_intent.succeeded` grava o cartão e pede a cobrança. Com o cartão salvo, a requisição só confere que ele existe.
- **Fila no banco:** a fila é a própria linha da assinatura pendente (decisão 015), com `next_charge_at`, `charge_attempts` e `last_charge_error`. Pedir a cobrança é um update condicional (só pendente); um índice parcial guarda só as linhas na fila.
- **Worker:** um job por minuto pega um lote com um único `UPDATE ... WHERE id IN (SELECT ... FOR UPDATE SKIP LOCKED)`, que adianta o `next_charge_at` como prazo de posse: um worker que morre deixa o lote para a próxima rodada. As chamadas à Stripe rodam em paralelo, com limite, fora de qualquer transação, e o resultado do lote inteiro é gravado num único statement.
- **Cobrança sem o cliente:** o pagamento é aberto uma vez por assinatura (chave de idempotência = ID da assinatura) e confirmado com `off_session: true` e o cartão salvo. Se ele já estava pago, a resposta é sucesso. O webhook `payment_intent.succeeded` ativa a assinatura e a tira da fila, como antes.
- **Falhas:** recusa do cartão, banco pedindo autenticação e cartão inexistente tiram da fila com o erro (só o cliente resolve). As outras tentam de novo, esperando o dobro a cada vez (1 minuto até 1 hora), até 8 tentativas.
- **A resposta ao cliente** é 202: o pedido foi aceito, não pago. Quem confirma o pagamento continua sendo o webhook.

## Consequências
- Mais fácil: uma falha passageira da Stripe, da rede ou do nosso processo não perde a venda; o mesmo caminho serve para a renovação, que nunca tem o cliente presente.
- Mais difícil: o cliente sai da tela sem saber se a cobrança passou; uma recusa vira um aviso depois, e a tela precisa mostrar "processando". O banco ainda pode pedir autenticação numa cobrança sem o cliente (raro, numa transação iniciada pela loja), e aí o cliente precisa ser chamado de volta.
- Aceitamos: até um minuto de espera entre o pedido e a cobrança; uma tentativa síncrona na própria requisição fica para depois, se a espera incomodar.
