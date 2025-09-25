class Game:

    class Builder:
        def __init__(self):
            self.dice = None
            self.board = None
            self.players = None

        def set_dice(self, dice: int):
            self.dice = dice
            return self

        def set_board(self, board: str):
            self.board = board
            return self

        def set_players(self, players: list):
            self.players = players
            return self

        def build(self):
            if self.dice is None or self.board is None or self.players is None:
                raise ValueError('Incomplete Builder')
            return self

    def __init__(self, builder: Builder):
        self.dice = builder.dice
        self.board = builder.board
        self.players = builder.players


builder = Game.Builder().set_dice(5).set_board('b1').set_players([])

game = builder.build()

print(builder, game)