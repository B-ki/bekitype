import sys


def loop_over_input(id_range_list: list[tuple[int, int]]) -> int:
    """Count how many ids are covered by the merged ranges"""
    count: int = 0
    ranges = sorted(id_range_list)
    cur_a, cur_b = ranges[0]
    count += cur_b - cur_a + 1
    for a, b in ranges[1:]:
        if a <= cur_b:
            if b > cur_b:
                count += b - cur_b
                cur_b = b
        else:
            count += b - a + 1
            cur_a, cur_b = a, b
    return count


def parse_ranges(text: str) -> list[tuple[int, int]]:
    """Transform lines like 3-5 into tuples like (3, 5)"""
    id_range_list: list[tuple[int, int]] = []
    for line in text.splitlines():
        a, b = line.split("-")
        id_range_list.append((int(a), int(b)))
    return id_range_list


def get_input(path: str) -> list[tuple[int, int]]:
    """Read the file and keep only the block of id ranges"""
    with open(path, "r") as f:
        id_range_txt, _ = f.read().split("\n\n")
    return parse_ranges(id_range_txt)


def check_example() -> None:
    """Make sure the merge works on a small example"""
    assert loop_over_input([(3, 5), (10, 14), (16, 20), (12, 18)]) == 14


def main():
    """Run the example check, then print the real result"""
    check_example()
    path = sys.argv[1] if len(sys.argv) > 1 else "input.txt"
    print(loop_over_input(get_input(path)))


if __name__ == "__main__":
    main()
