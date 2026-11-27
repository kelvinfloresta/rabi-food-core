# 011. Excluir uma categoria nunca tira produtos da vitrine

- Status: Aceita
- Data: 2026-11-27

## Contexto
A categoria organiza a vitrine; ela não decide o que o estabelecimento vende. Se reorganizar o catálogo pudesse esconder um produto, o estabelecimento perderia vendas sem perceber, e o cliente Decidido não encontraria o que veio buscar (006). Ao mesmo tempo, obrigar o estabelecimento a mover cada produto antes de excluir uma categoria transforma uma arrumação simples em trabalho, justamente no lugar onde a plataforma deveria facilitar a gestão.

## Decisão
- Organizar o catálogo nunca muda o que está à venda.
- O estabelecimento pode reorganizar as categorias sem ser bloqueado.

Na prática:
- Excluir uma categoria é sempre permitido, mesmo com produtos ativos nela.
- Os produtos dessa categoria continuam ativos e ficam sem categoria.
- A vitrine mostra os produtos sem categoria numa seção **Outros**, depois das categorias, e só quando existe algum.

## Consequências
- Nenhum produto ativo some da vitrine por causa de uma categoria excluída.
- Uma exclusão por engano espalha os produtos em "Outros" até o estabelecimento recategorizá-los. Aceitamos: é visível e reversível, ao contrário de um produto escondido.
- O painel de gestão deve avisar, antes de excluir, quantos produtos ativos irão para "Outros". A conta é feita no painel, sobre a lista de produtos que ele já carregou, sem outra chamada ao backend.
- Essa lista vem de uma vez, sem paginação, porque cada estabelecimento tem poucos produtos. A leitura tem um limite técnico de produtos por estabelecimento: acima dele, a lista e o aviso ficam incompletos, e os produtos excedentes não aparecem na vitrine. Se um estabelecimento se aproximar do limite, a leitura precisa ser revista.
