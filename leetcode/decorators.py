# Function Decorator

def outer(func):
    def inner():
        return "decorated " + func()

    return inner

@outer
def sample():
    return "sample"

f1 = outer(sample)

print(f1())


print(sample())



# Class Decorator

def outer1(cls):
    def say_hello(self):
        print("hello")
    cls.say_hello = say_hello
    return cls


@outer1
class Sample:
    pass


# Decorated_Sample = outer(Sample)

S2 = outer1(Sample)

s3 = S2()
s3.say_hello()

s1 = Sample()
s1.say_hello()

