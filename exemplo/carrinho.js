/**
 * Cria um carrinho vazio para a lojinha de mudas.
 * @returns {{itens: Array, cupom: string|null}} o carrinho novo
 */
export function criarCarrinho() {
  return { itens: [], cupom: null };
}

/**
 * Aplica um cupom de desconto ao carrinho.
 * @param {object} carrinho o carrinho da compra
 * @param {string} codigo o código do cupom
 */
export const aplicarCupom = (carrinho, codigo) => {
  carrinho.cupom = codigo;
  return carrinho;
};

export const fecharCompra = (carrinho) => {
  return { totalItens: carrinho.itens.length, cupom: carrinho.cupom };
};

export function limparCarrinho(carrinho) {
  carrinho.itens = [];
  carrinho.cupom = null;
}
