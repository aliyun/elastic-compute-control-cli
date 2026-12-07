cask "ecctl" do
  version "0.3.1"
  on_macos do
    on_arm do
      sha256 "aaceef88b6ced997fb7336a28edb826c6f2fafdfc0fc73348f0e5be0f80bb806"
      url "https://ros-public-tools.oss-cn-beijing.aliyuncs.com/github-releases/aliyun/elastic-compute-control-cli/#{version}/ecctl_#{version}_darwin_arm64.tar.gz"
    end
    on_intel do
      sha256 "2f509feb9e27ba9d4713c1fb38c453822a98586b4a522d4c2da8e1c67059127e"
      url "https://ros-public-tools.oss-cn-beijing.aliyuncs.com/github-releases/aliyun/elastic-compute-control-cli/#{version}/ecctl_#{version}_darwin_amd64.tar.gz"
    end
  end
  name "ecctl"
  desc "Agent-first command-line controller for Alibaba Cloud elastic computing resources"
  homepage "https://github.com/aliyun/elastic-compute-control-cli"
  livecheck do
    skip "Auto-generated on release."
  end
  depends_on :macos
  binary "ecctl"
  postflight_steps do
    on_macos do
      run "/usr/bin/xattr", args: ["-dr", "com.apple.quarantine", "{{staged_path}}/ecctl"]
    end
  end
end
