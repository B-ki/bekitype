import sys


def is_invalid_id(string_id: str) -> int:
    """Return the id if it is a sequence repeated at least twice, else 0"""
    count = 0
    length = len(string_id)
    half_length = int(length / 2)
    for start in range(1, half_length + 1):
        s = string_id[0:start]
        if string_id == s * int(length / start):
            count += int(string_id)
            break
    return count


def loop_over_input(tuple_list: list[tuple]) -> int:
    """Add all the invalid ids found in every range"""
    count = 0
    for tup in tuple_list:
        for i in range(tup[0], tup[1] + 1):
            count += is_invalid_id(str(i))
    return count


def get_input(path: str) -> list:
    """Read a line like 11-22,95-115 into a list of tuples"""
    with open(path, 'r') as file:
        lines = file.readlines()
    tuple_list: list[tuple] = []
    for id_range in lines[0].split(','):
        start, end = map(int, id_range.split('-'))
        tuple_list.append((start, end))
    return tuple_list


def check_example() -> None:
    """Make sure the result is right on a small example"""
    ranges = [(11, 22), (95, 115), (998, 1012), (222220, 222224)]
    assert loop_over_input(ranges) == 11 + 22 + 99 + 111 + 999 + 1010 + 222222


def main():
    """Run the example check, then print the real result"""
    check_example()
    path = sys.argv[1] if len(sys.argv) > 1 else 'input.txt'
    print(loop_over_input(get_input(path)))


if __name__ == "__main__":
    main()
