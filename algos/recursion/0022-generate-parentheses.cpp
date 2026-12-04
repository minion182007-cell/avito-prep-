#include <algorithm>
#include <iostream>
#include <stack>
#include <thread>
#include <vector>
#include <cmath>
using namespace std;

class Solution {
public:
    vector<string> generateParenthesis(int n) {
        vector<string> answer;
        Bactracking(answer,"",0,0,n);
    }

private:
    void Bactracking(vector<string> &vec, string cur, int open, int close, int max) {
        if (cur.size()==max*2) {
            vec.push_back(cur);
            return;
        }

        if (open<max) {
            Bactracking(vec,cur+"(",open+1,close,max);
        }

        if (close<open) {
            Bactracking(vec,cur+")",open,close+1,max);
        }
    }
};
