import re


def parse_multiple_pattern(text: str) -> list:
    """Find mul(A,B) with A and B of 1 to 3 digits, do() and don't()"""
    pattern = r"mul\((\-?\d{1,3})\,(\-?\d{1,3})\)|(do\(\))|(don't\(\))"
    matches = re.findall(pattern, text)
    result = []
    for match in matches:
        if match[0] and match[1]:
            result.append(int(match[0]) * int(match[1]))
        else:
            if match[2]:
                result.append("do")
            else:
                result.append("dont")
    return result


def treat_result(parsed_list: list) -> int:
    """Add numbers in the list, skipping everything between dont and do"""
    i = 0
    total = 0
    len_list = len(parsed_list)
    while i < len_list:
        if parsed_list[i] == "do":
            i += 1
        elif parsed_list[i] == "dont":
            while i < len_list and parsed_list[i] != "do":
                i += 1
        else:
            total += int(parsed_list[i])
            i += 1
    return total


def get_input(file_path: str) -> str:
    """Get the input as one single line of text"""
    with open(file_path, "r") as file:
        return file.read().replace("\n", "")


def check_example() -> None:
    """Make sure the parser works on a small example"""
    text = "xmul(2,4)&mul[3,7]!^don't()_mul(5,5)+do()?mul(8,5)"
    assert treat_result(parse_multiple_pattern(text)) == 48


def main():
    """Run the example check, then print the real result"""
    check_example()
    input_list = parse_multiple_pattern(get_input("input.txt"))
    print(treat_result(input_list))


if __name__ == "__main__":
    main()
