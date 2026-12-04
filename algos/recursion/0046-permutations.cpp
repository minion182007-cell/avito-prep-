class Solution {
public:
    vector<vector<int> > permute(vector<int> &nums) {
        vector<vector<int> > vec;
        vector<int> cur;
        Bactracking(vec, cur, nums);
        return vec;
    }

private:
    void Bactracking(vector<vector<int> > &vec, vector<int> &cur, vector<int> &nums) {
        if (cur.size() == nums.size()) {
            vec.push_back(cur);
            return;
        }
        for (int i = 0; i < nums.size(); ++i) {
            if (find(cur.begin(), cur.end(), nums[i]) == cur.end()) {
                cur.push_back(nums[i]);
                Bactracking(vec, cur, nums);
                cur.pop_back();
            }
        }
    }
};
