import sys


def get_input(file_path: str) -> list[list[list[int]]]:
    """Split the file into the ordering rules and the page updates"""
    p1_input = []
    p2_input = []
    change = False
    with open(file_path, "r") as file:
        for line in file:
            if change == False:
                if line == "\n":
                    change = True
                    continue
                else:
                    p1_input.append([int(n) for n in line.strip().split("|")])
            else:
                p2_input.append([int(n) for n in line.strip().split(",")])
    return [p1_input, p2_input]


def create_dict_before(p1: list[list[int]]) -> dict[int, list[int]]:
    """For each page, list the pages that must come after it"""
    dict_before: dict[int, list[int]] = {}
    for line in p1:
        if line[0] not in dict_before:
            dict_before[line[0]] = [line[1]]
        else:
            dict_before[line[0]].append(line[1])
    return dict_before


def check_instruction(instruction: list[int],
                      dict_before: dict[int, list[int]]) -> bool:
    """Check that no page appears before a page it must follow"""
    for i in range(1, len(instruction)):
        for j in range(0, i):
            if (
                    instruction[i] in dict_before
                    and instruction[j] in dict_before[instruction[i]]
                ):
                return False
    return True


def check_all_instructions(p2: list[list[int]],
                           dict_before: dict[int, list[int]]) -> int:
    """Add the middle page of every update that is in the right order"""
    count = 0
    for instruction in p2:
        if check_instruction(instruction, dict_before):
            count += instruction[int(len(instruction) / 2)]
    return count


def main():
    """Print the sum of the middle pages"""
    path = sys.argv[1] if len(sys.argv) > 1 else "input.txt"
    p1, p2 = get_input(path)
    dict_before = create_dict_before(p1)
    print(check_all_instructions(p2, dict_before))


if __name__ == "__main__":
    main()
