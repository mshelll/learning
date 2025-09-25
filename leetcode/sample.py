from abc import ABC, abstractmethod

class Animal(ABC):

    @abstractmethod
    def make_sound(self):
        pass

    def display(self):
        print("HI")


class Dog(Animal):

    def make_sound(self):
        print("BARK")


class Sample(object):
    var1: str

    def __init__(cls):
        cls.var1 = 6

s = Sample()

print(s.var1)

