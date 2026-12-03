cask "ecctl" do
  version "0.3.0"
  on_macos do
    on_arm do
      sha256 "3057a60a0c6914bf4cfaa984f0a04f76247f337a60daeab47bd691c84b2279f7"
      url "https://ros-public-tools.oss-cn-beijing.aliyuncs.com/github-releases/aliyun/elastic-compute-control-cli/#{version}/ecctl_#{version}_darwin_arm64.tar.gz"
    end
    on_intel do
      sha256 "6ff55536721695a17bad68083925875bea8b247a9e541d0ca2c1d8cee6365e16"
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
