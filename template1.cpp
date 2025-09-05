#include <iostream>
using namespace std;

// 함수 템플릿: 어떤 타입이든 받아서 두 값 중 큰 값을 리턴
template <typename T>
T myMax(T a, T b) {
    return (a > b) ? a : b;
}

int main() {
    cout << myMax(3, 7) << endl;       // int
    cout << myMax(3.14, 2.71) << endl; // double
    cout << myMax('a', 'z') << endl;   // char
    return 0;
}

