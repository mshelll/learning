
from threading import Lock, Thread 

class SingletonMeta(type):

    __instances = {}
    __lock: Lock = Lock()

    def __call__(cls, *args, **kwargs):
        if cls not in cls.__instances:
            instance = super().__call__(*args, **kwargs)
            cls.__instances[cls] = instance

        return cls.__instances[cls]


class Singleton(metaclass=SingletonMeta):

    val: str = None

    def __init__(self, val):
        self.val = val

    def buisness_logic(self):
        pass


def test_singleton(val: str) -> None:
    s1 = Singleton(val)
    print(s1.val)


if __name__ == '__main__':
    t1 = Thread(target=test_singleton, args=("foo",))
    t2 = Thread(target=test_singleton, args=("bar",))
    t1.start()
    t2.start()