#include <iostream>
#include <vector>
using namespace std;

int main() {
    vector<int> v;   // 빈 벡터 생성

    // 1. push_back() : 맨 뒤에 원소 추가
    v.push_back(10);
    v.push_back(20);
    v.push_back(30);

    // 출력
    cout << "After push_back: ";
    for (int x : v) cout << x << " ";
    cout << endl;

    // 2. pop_back() : 맨 뒤 원소 제거
    v.pop_back();
    cout << "After pop_back: ";
    for (int x : v) cout << x << " ";
    cout << endl;

    // 3. insert() : 특정 위치에 삽입
    v.insert(v.begin() + 1, 15);  // 두 번째 위치에 15 삽입
    cout << "After insert: ";
    for (int x : v) cout << x << " ";
    cout << endl;

    // 4. erase() : 특정 위치 삭제
    v.erase(v.begin()); // 첫 번째 원소 삭제
    cout << "After erase: ";
    for (int x : v) cout << x << " ";
    cout << endl;

    // 5. size() : 크기 확인
    cout << "Vector size = " << v.size() << endl;

    // 6. at() : 범위 검사 포함 접근 (안전)
    cout << "Element at index 1 = " << v.at(1) << endl;

    return 0;
}

