
arr = [1, 4, 7, 8, 9, 10, 11]

target = 6

l = 0
r = len(arr)

res = -1

while l < r:
    m = (l+r)//2

    print(f'{l=} {m=} {r=} {res=}')

    if arr[m] < target:
        l = m+1
    else:
        r =  m

print(f'{l=} {m=} {r=} ', arr[l])

