'''
The size of our EOS software releases grows over time. We want to understand why new is as large as it is. Given some data about the RPMs and their sizes in old and new, write a script to analyze why new is so large and what has changed between old and new.
  oldRelease = [('jericho', 1232), ('sand', 232), ('strata', 323)...] - m
  newRelease = [('jericho', 122),  ('strata', 323),( 'tofino', 2343)...] - n

  Print the diff between old and new -
  1.) Files that have been modified
  2.) Files that have been added
  3.) Files that have been deleted

  Space - o(m + n)
  Time - o(m + n)

  If the lists are sorted based on the file names in alphabetical scening order, can we do better?

  Space - o(1)
  Time - o(max(m,n))

  Top K culprit files that are most responsible for thew release size increase
  10mb -> 0mb = X
  10mb -> 5mb = X
  5mb -> 10mb = 5mb
  0mb -> 10mb = 10mb

  Space - o(k)
  Time - o()

  pop, push top
  declare 2 lists of objects - oldRelease and newRelease
  File
'''

class File:
    def __init__(self, name, size) -> None:
        self.name = name
        self.size = size

    def __str__(self) -> str:
        return f'{self.name}:{self.size}'

    def __lt__(self, elem):
        return self.size <= elem.size



def outer(func):
    def inner(func):
        #modify  func invoke

    return inner


Difference between range vs xrange

f = File('jericho', 231)
print(f)

jericho:231

HTTPs


def analyze(newRelease, oldRelease):


    k = 1

    def addtoheap(heap, elem, k):

        if len(heap) > k:
            hq.heapreplace(heap, elem)
        else:
            hq.heappush(heap, elem)

    m = len(oldRelease)
    n = len(newRelease)
    i = 0 
    j = 0


    from heapq import heapq as hq

    heap = []

    while i < m and j < n:

        if newRelease[j].name == oldRelease[i].name:
            if newRelease[j].size > oldRelease[i].size:
                val = newRelease[j].size - oldRelease[i].size
                name = newRelease[j].name
                addtoheap(heap, (val, name), k)
            i += 1
            j += 1

        if newRelease[j].name < oldRelease[i].name:
            val = newRelease[j].size
            name = newRelease[j].name
            addtoheap(heap, (val, name), k)
            i += 1

        if oldRelease[i].name < newRelease[j].name:
            j += 1


new = [File('jer', 2)]

old = [File('jer', 3)]

analyze(new, old)




