# Changelog
## Unreleased
### Changed

### Added
* Support for `AssumeRoleWithWebIdentity` via the new `aws_web_identity_role_arn` and `aws_web_identity_token_file` arguments, which default to the standard `AWS_ROLE_ARN` and `AWS_WEB_IDENTITY_TOKEN_FILE` environment variables so EKS IRSA works with no configuration ([#89](https://github.com/opensearch-project/terraform-provider-opensearch/issues/89))

### Fixed
* `opensearch_monitor` no longer shows a change on every plan for the trigger and action ids OpenSearch generates inside a wrapped trigger such as `query_level_trigger` ([#100](https://github.com/opensearch-project/terraform-provider-opensearch/issues/100))

## [1.0.0] - 2023-04-15
### Added
* Release 1.0 based on phillbaker/terraform-provider-elasticsearch
