
class Solution {
public:
    int climbStairs(int n) {
        int prevprev = 1;
        int prev = 2;
        int sol;

        if(n <= 2) return n;

        for(int i = 3; i<=n; i++) {
            sol = prevprev + prev;
            prevprev = prev;
            prev = sol;
        }

        return sol;
    }
};
