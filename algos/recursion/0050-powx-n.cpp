// Pow(x, n) — https://leetcode.com/problems/powx-n/
// Тема: рекурсия, быстрое возведение в степень
// Идея: x^n = (x^(n/2))^2, при нечётном n ещё умножаем на x. Каждый вызов вдвое уменьшает n.
//       n < 0 сводим к положительной степени: x^n = 1 / x^(-n).
// Сложность: O(log n) время, O(log n) память под стек вызовов
// Заметка: ловушки — n = INT_MIN (поэтому long long, иначе -n переполняется) и half нужно посчитать
//          один раз и сохранить: два вызова подряд вернули бы сложность к O(n).
// Статус: c подсказкой
// Дата: 30.11.2026

class Solution {
public:
    double myPow(double x, long long n) {
        if (n == 0) return 1.0;

        if (n < 0) {
            return 1.0 / myPow(x, -n);
        }

        double half = myPow(x, n / 2);

        if (n % 2 == 0) {
            return half * half;
        }
        return half * half * x;
    }
};
