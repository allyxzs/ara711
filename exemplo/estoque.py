"""Estoque de mudas da estufa."""


class Estoque:
    """Prateleiras da estufa: quantas mudas de cada espécie há."""

    def __init__(self):
        """Começa com as prateleiras vazias."""
        self.mudas = {}

    def reservar(self, especie, quantidade):
        """Reserva mudas para um pedido.

        Devolve True se havia mudas suficientes; senão, não mexe
        no estoque e devolve False.
        """
        if self.mudas.get(especie, 0) < quantidade:
            return False
        self.mudas[especie] -= quantidade
        return True

    def liberar(self, especie, quantidade):
        self.mudas[especie] = self.mudas.get(especie, 0) + quantidade

    def nivel(self, especie):
        """Quantas mudas da espécie ainda estão na prateleira."""
        return self.mudas.get(especie, 0)
