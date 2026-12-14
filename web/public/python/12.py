import sys


def get_highest_joltage(bank: str) -> int:
    """Pick 12 batteries in order to make the highest number"""
    list_int = [int(c) for c in bank]
    bank_list = []
    for i in range(1, 13):
        restricted_list = list_int
        if i != 12:
            restricted_list = list_int[:-(12 - i)]
        max_int = max(restricted_list)
        index = restricted_list.index(max_int)
        list_int = list_int[index + 1:]
        bank_list.append(max_int)
    return int("".join(map(str, bank_list)))


def loop_over_input(list_input: list[str]) -> int:
    """Add the highest joltage of every bank"""
    count = 0
    for line in list_input:
        count += get_highest_joltage(line)
    return count


def get_list_input(path: str) -> list[str]:
    """Read one bank of batteries per line"""
    with open(path, "r") as file:
        return [line.strip() for line in file.readlines()]


def check_example() -> None:
    """Make sure the result is right on the four example banks"""
    assert ((get_highest_joltage("987654321111111")
        + get_highest_joltage("811111111111119")
        + get_highest_joltage("234234234234278")
        + get_highest_joltage("818181911112111"))
        == 3121910778619)


def main():
    """Run the example check, then print the real result"""
    check_example()
    path = sys.argv[1] if len(sys.argv) > 1 else "input.txt"
    print(loop_over_input(get_list_input(path)))


if __name__ == "__main__":
    main()
