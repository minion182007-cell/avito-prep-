

class Solution {
public:
    int threeSumClosest(vector<int> &nums, int target) {
        sort(nums.begin(), nums.end());
        int n = nums.size();
        int best=nums[0]+nums[1]+nums[2];
        for (int i = 0; i < n-2; ++i) {
            if (i>0 && nums[i]==nums[i-1]) {
                continue;
            }
            int left = i + 1;
            int right = n - 1;
            while (left < right) {
                int sum = nums[right] + nums[left] + nums[i];
                if (sum==target) {
                    return sum;
                }
                if (abs(sum-target)< abs(best-target)) {
                    best=sum;
                }
                if (sum<target ) {
                    left++;
                }else  {
                    right--;
                }
            }
        }
        return best;
    }
};