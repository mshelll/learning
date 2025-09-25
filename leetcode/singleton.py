class SingletonMeta(type):

    __instances = {}

    def __call__(cls, *args, **kwargs):
        if cls not in cls.__instances:
            instance = super().__call__(*args, **kwargs)
            cls.__instances[cls] = instance

        return cls.__instances[cls]


class Singleton(metaclass=SingletonMeta):

    def __init__(self, val):
        self.val = val

    def buisness_logic(self):
        pass

s1 = Singleton(5)
s2 = Singleton(4)


print(s1.val == s2.val)

print(id(s1) == id(s2))
