from enum import Enum 

class Coin(Enum):
    PENNY = 1
    NICKEL = 5
    DIME = 3
    QUARTER = 4

    def __init__(self, value):
        self.coin_value = value

    def get_value(self):
        return self.coin_value


print(type(Coin.DIME))

print(Coin.DIME.get_value()+Coin.NICKEL.get_value())
