# Security Policy

## Supported versions

Security fixes are released for the latest minor version of the provider.

| Version | Supported |
| ------- | --------- |
| 1.2.x   | Yes       |
| < 1.2   | No        |

## Reporting a vulnerability

Do not open a public issue, pull request or discussion for a security problem.

Report it privately through GitHub: open the repository's **Security** tab and choose **Report a vulnerability**. Include:

- the affected provider version and Terraform version
- the resource or data source involved
- steps or configuration to reproduce, with any credentials, hostnames and addresses removed
- the impact you observed

We will acknowledge the report, keep you updated while we investigate, and credit you in the release notes if you wish.

## Verifying releases

Every release is signed with the OmniDDI release key:

```
F53B FE31 07AA 4C31 5F20  0E8A 7A64 8531 C047 85D8
```

Terraform checks this signature automatically when it installs the provider from the Terraform Registry. Each release also carries GitHub build provenance and SBOM attestations, which you can check with:

```bash
gh attestation verify terraform-provider-omniddi_<version>_<os>_<arch>.zip --repo Akamai-DDI/terraform-provider-omniddi
```
