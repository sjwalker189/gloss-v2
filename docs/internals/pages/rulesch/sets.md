title: Sets of small numbers
tab: Sparse sets
chapter: 4.4
place: 3
need: Required. Any set will do in a first version, but its order has to be this one if the code is to be the compiler's.
search: The sparse set and the sparse map of the Gloss compiler, which add, remove, find and empty in constant time, with the order of their members, and the lists that say which values use a value.

Nearly every pass keeps sets of values or of blocks: those that are live, those that were seen. Their numbers are small and dense, from 1 up to a few thousand. A list with a truth value for each number is quick, but it has to be cleared before it is used again, and a pass over a function with thousands of blocks may empty its set at each of them. A hash map is slower at everything.

## Two lists that check each other

A [[sparse set]] for numbers below n has two lists. `dense` holds the members, one behind the other. `sparse` has n entries: for a member, its place in `dense`. For any other number the entry may hold anything.

```pseudo | x is in the set if the two lists agree about it.
has(x):
    i <- sparse[x]
    return i < length of dense
            and dense[i] = x

add(x):
    if not has(x):
        sparse[x] <- length of dense
        add x at the end of dense

remove(x):
    if has(x):
        i <- sparse[x]
        last <- the last of dense
        dense[i] <- last
        sparse[last] <- i
        make dense one shorter

clear():
    make dense empty
```

An entry of `sparse` that is left over from earlier points past the end of `dense`, or at some other member. In both cases `has` notices. So nothing has to be cleared but the length of `dense`, and a set can be handed from one function to the next as it is. Only its first use costs n steps, because a list in Gloss starts with zeros.

```rulesch-set 8 | A set of numbers below 8. After `clear`, the entry of 7 in `sparse` is still 0, and `dense` has no place 0. If 2 came next, 7 would find it there, and still not be a member.
add 5
add 2
add 7
remove 5
has 5
has 2
clear
has 7
add 2
has 7
```

**The order of the members** is that in which they were added, until one is removed: the last one takes its place. Whoever goes through `dense` meets them in this order. It is not sorted, but it is the same in every run, which a hash map does not promise. The compiler relies on that: the same source has to give the same bytes.

Do not remove members while you go through `dense` from the start. The last one moves to a place that you have passed. Going from the end to the start is safe.

`remove` works for the last member too: it is put into its own place, and then cut off.

**The size.** The compiler rounds n up to a power of two, at least 32, and keeps sets that are not in use for each such size. So a set may be larger than asked for. That is never seen, because nobody asks how many numbers fit.

## With a value for each member

A **sparse map** has pairs (key, value) in `dense`, and `has` compares the key. Setting a key that is there changes its value where it stands. Setting a new one adds it at the end. The value of a key that is not there is 0, and there is a second answer that says so.

The places where [[live => liveness]] values are used next are in such a map, with a position in the source beside each. In that kind the value of a missing key is -1.

## Who uses a value

A value has a list of its arguments, but it does not know who has it as an argument. It knows only how many: its count of uses, in which each argument of a value and each [[control => 4.2]] of a block counts one. Nearly all passes get along with that number. To keep lists of the users would cost time at every change.

[[Moving code out of loops => 4.18]] needs the lists. They are made for all values at once, in one list, and are good until the function is changed.

```pseudo | For each value the values that use it: those from users[start[x]] on, up to users[start[x + 1]].
start[x] <- the count of uses of x,
        for every number x, or 0
sum <- 0
for each x, from the smallest:
    sum <- sum + start[x]
    start[x] <- sum
users <- a list of sum entries, all none
for each block, and each value v in it:
    for each argument a of v:
        start[a] <- start[a] - 1
        users[start[a]] <- v
for each block, and each control c of it:
    start[c] <- start[c] - 1
```

For the last x the part ends where `users` does.

After the second loop `start[x]` is the end of the part of x, and each user that is written moves it down by one. The controls come last, so their entries, which stay none, are the first of a part, and whoever reads the part skips them. A value that has x as an argument twice is in the list of x twice.

## Testing your own

Keep a plain set beside it, do the same random steps to both, and compare the members after each. For the order, compare with the table above. For the lists of users, count how often each value is an argument, and compare.
