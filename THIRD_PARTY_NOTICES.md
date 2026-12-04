# Third-party notices

The files below are copied from third-party sources. They are not covered by this
repository's [LICENSE](LICENSE); each keeps its own licence, and the notices those
licences require are reproduced here. Per-file source paths and commits for
`bench/recorded/` are in [`bench/recorded/sources.json`](bench/recorded/sources.json);
each `bench/real/` file names its source page in its first lines.

Two sources the benchmark reads are **not** stored here, and
[`bench/make_corpus.py`](bench/make_corpus.py) fetches them from their public
location (list in [`bench/manifest.json`](bench/manifest.json)):

- the issue corpus (`bench/corpus/`), what-if output that users pasted into issues of
  [Azure/arm-template-whatif](https://github.com/Azure/arm-template-whatif/issues);
  every GUID is replaced as it is fetched;
- `bench/real/repo-biceplessons.txt`, from
  [Gordonby/BicepLessons](https://github.com/Gordonby/BicepLessons/blob/main/ParentChildDelete.md),
  which has no licence.

## Azure CLI (MIT)

- Files: `bench/recorded/azure-cli_*.json` (6 files).
- Source: [Azure/azure-cli](https://github.com/Azure/azure-cli) at commit
  `eb893a4d4bcc98cd156e451234bc7ffe3bf4bd84`,
  `src/azure-cli/azure/cli/command_modules/resource/tests/latest/recordings/test_*what_if*.yaml`.
- Changes: the what-if response body was taken out of each recording; identical polls
  were merged. GUIDs are as published.
- Notice: Copyright (c) 2016 Microsoft Corporation. MIT License, text below.

## Azure PowerShell (Apache License 2.0)

- Files: `bench/recorded/azure-powershell_*.json` (16 files).
- Source: [Azure/azure-powershell](https://github.com/Azure/azure-powershell) at commit
  `050dbd9bce4429e12970cacc58997214e1712510`,
  `src/Resources/Resources.Test/SessionRecords/Microsoft.Azure.Commands.Resources.Test.ScenarioTests.DeploymentWhatIfTests/*.json`.
- Licence: Apache License, Version 2.0, as in the repository's `LICENSE.txt`; full text
  below. The repository has no NOTICE file.
- Changes made here: the what-if response body was taken out of each session record,
  identical polls were merged, and every GUID was replaced by a numbered zero-pattern
  GUID (`00000000-0000-0000-0000-000000000001` and so on).
- Licensor: Microsoft Corporation.

## Azure REST API specifications (MIT)

- File: `bench/recorded/rest-api-specs_PostDeploymentWhatIfOnResourceGroup-2025-04-01.json`.
- Source: [Azure/azure-rest-api-specs](https://github.com/Azure/azure-rest-api-specs) at
  commit `9fa4a09d309bcbcb4adfed7b1fe8c1bd4ad9f48d`,
  `specification/resources/resource-manager/Microsoft.Resources/deployments/stable/2025-04-01/examples/PostDeploymentWhatIfOnResourceGroup.json`.
- Changes: the example's response body was taken out.
- Notice: Copyright (c) 2017 Microsoft. MIT License, text below.

## BicepWhatIfReport (MIT)

- File: `bench/recorded/weekendclimber-BicepWhatIfReport_report.json`.
- Source: [weekendclimber/BicepWhatIfReport](https://github.com/weekendclimber/BicepWhatIfReport)
  at commit `8d6691d56b0bf600982c41907d11a32c03107a31`,
  `src/AzureDevOpsExtension/task/tests/report.json`.
- Changes: every GUID was replaced by a numbered zero-pattern GUID.
- Notice: Copyright (c) 2025 Weekendclimber. MIT License, text below.

## az-deployment-denoise (MIT)

- File: `bench/real/repo-denoise-readme.txt`.
- Source: [ottijp/az-deployment-denoise](https://github.com/ottijp/az-deployment-denoise/blob/main/README.md), `README.md`.
- Changes: only the example what-if output was kept, under a two-line header.
- Notice: Copyright 2024 Satoshi Sakao. MIT License, text below.

## Microsoft Learn documentation (CC BY 4.0)

- Files: `bench/real/docs-arm-vnet.txt`, `bench/real/docs-bicep-utcnow.txt`,
  `bench/real/docs-bicep-vnet.txt`, `bench/real/docs-stacks-drift.txt`,
  `bench/real/docs-stacks-props.txt`.
- Source: [MicrosoftDocs/azure-docs](https://github.com/MicrosoftDocs/azure-docs),
  `articles/azure-resource-manager/templates/deploy-what-if.md`,
  `articles/azure-resource-manager/bicep/deploy-what-if.md` and
  `articles/azure-resource-manager/bicep/deployment-stacks-what-if.md`.
- Attribution: Microsoft and the azure-docs contributors. Licensed under
  [Creative Commons Attribution 4.0 International](https://creativecommons.org/licenses/by/4.0/)
  (the repository's `LICENSE`; code in it is under MIT, `LICENSE-CODE`).
- Changes: only the example what-if output was kept, under a two-line header.

## OneUptime blog (CC BY 4.0)

- File: `bench/real/blog-oneuptime-plan.txt`.
- Source: "How to Use Bicep What-If Deployments to Preview Azure Infrastructure Changes" by
  [nawazdhandala](https://www.github.com/nawazdhandala), in
  [OneUptime/blog](https://github.com/OneUptime/blog/blob/master/posts/2026-02-16-how-to-use-bicep-what-if-deployments-to-preview-azure-infrastructure-changes/README.md)
  (commit `ef141fb2cdd2514d0a1c1a82d188a7165698760c`).
- Licence: [Creative Commons Attribution 4.0 International](https://creativecommons.org/licenses/by/4.0/)
  (the repository's `LICENSE`).
- Changes: only the example what-if output was kept, under a two-line header.

## MIT License

Applies to the Azure CLI, Azure REST API specifications, BicepWhatIfReport and
az-deployment-denoise files above, each with its copyright line as given there.

```text
Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## Apache License 2.0

Applies to the Azure PowerShell files above.

```text
                                 Apache License
                           Version 2.0, January 2004
                        http://www.apache.org/licenses/

   TERMS AND CONDITIONS FOR USE, REPRODUCTION, AND DISTRIBUTION

   1. Definitions.

      "License" shall mean the terms and conditions for use, reproduction,
      and distribution as defined by Sections 1 through 9 of this document.

      "Licensor" shall mean the copyright owner or entity authorized by
      the copyright owner that is granting the License.

      "Legal Entity" shall mean the union of the acting entity and all
      other entities that control, are controlled by, or are under common
      control with that entity. For the purposes of this definition,
      "control" means (i) the power, direct or indirect, to cause the
      direction or management of such entity, whether by contract or
      otherwise, or (ii) ownership of fifty percent (50%) or more of the
      outstanding shares, or (iii) beneficial ownership of such entity.

      "You" (or "Your") shall mean an individual or Legal Entity
      exercising permissions granted by this License.

      "Source" form shall mean the preferred form for making modifications,
      including but not limited to software source code, documentation
      source, and configuration files.

      "Object" form shall mean any form resulting from mechanical
      transformation or translation of a Source form, including but
      not limited to compiled object code, generated documentation,
      and conversions to other media types.

      "Work" shall mean the work of authorship, whether in Source or
      Object form, made available under the License, as indicated by a
      copyright notice that is included in or attached to the work
      (an example is provided in the Appendix below).

      "Derivative Works" shall mean any work, whether in Source or Object
      form, that is based on (or derived from) the Work and for which the
      editorial revisions, annotations, elaborations, or other modifications
      represent, as a whole, an original work of authorship. For the purposes
      of this License, Derivative Works shall not include works that remain
      separable from, or merely link (or bind by name) to the interfaces of,
      the Work and Derivative Works thereof.

      "Contribution" shall mean any work of authorship, including
      the original version of the Work and any modifications or additions
      to that Work or Derivative Works thereof, that is intentionally
      submitted to Licensor for inclusion in the Work by the copyright owner
      or by an individual or Legal Entity authorized to submit on behalf of
      the copyright owner. For the purposes of this definition, "submitted"
      means any form of electronic, verbal, or written communication sent
      to the Licensor or its representatives, including but not limited to
      communication on electronic mailing lists, source code control systems,
      and issue tracking systems that are managed by, or on behalf of, the
      Licensor for the purpose of discussing and improving the Work, but
      excluding communication that is conspicuously marked or otherwise
      designated in writing by the copyright owner as "Not a Contribution."

      "Contributor" shall mean Licensor and any individual or Legal Entity
      on behalf of whom a Contribution has been received by Licensor and
      subsequently incorporated within the Work.

   2. Grant of Copyright License. Subject to the terms and conditions of
      this License, each Contributor hereby grants to You a perpetual,
      worldwide, non-exclusive, no-charge, royalty-free, irrevocable
      copyright license to reproduce, prepare Derivative Works of,
      publicly display, publicly perform, sublicense, and distribute the
      Work and such Derivative Works in Source or Object form.

   3. Grant of Patent License. Subject to the terms and conditions of
      this License, each Contributor hereby grants to You a perpetual,
      worldwide, non-exclusive, no-charge, royalty-free, irrevocable
      (except as stated in this section) patent license to make, have made,
      use, offer to sell, sell, import, and otherwise transfer the Work,
      where such license applies only to those patent claims licensable
      by such Contributor that are necessarily infringed by their
      Contribution(s) alone or by combination of their Contribution(s)
      with the Work to which such Contribution(s) was submitted. If You
      institute patent litigation against any entity (including a
      cross-claim or counterclaim in a lawsuit) alleging that the Work
      or a Contribution incorporated within the Work constitutes direct
      or contributory patent infringement, then any patent licenses
      granted to You under this License for that Work shall terminate
      as of the date such litigation is filed.

   4. Redistribution. You may reproduce and distribute copies of the
      Work or Derivative Works thereof in any medium, with or without
      modifications, and in Source or Object form, provided that You
      meet the following conditions:

      (a) You must give any other recipients of the Work or
          Derivative Works a copy of this License; and

      (b) You must cause any modified files to carry prominent notices
          stating that You changed the files; and

      (c) You must retain, in the Source form of any Derivative Works
          that You distribute, all copyright, patent, trademark, and
          attribution notices from the Source form of the Work,
          excluding those notices that do not pertain to any part of
          the Derivative Works; and

      (d) If the Work includes a "NOTICE" text file as part of its
          distribution, then any Derivative Works that You distribute must
          include a readable copy of the attribution notices contained
          within such NOTICE file, excluding those notices that do not
          pertain to any part of the Derivative Works, in at least one
          of the following places: within a NOTICE text file distributed
          as part of the Derivative Works; within the Source form or
          documentation, if provided along with the Derivative Works; or,
          within a display generated by the Derivative Works, if and
          wherever such third-party notices normally appear. The contents
          of the NOTICE file are for informational purposes only and
          do not modify the License. You may add Your own attribution
          notices within Derivative Works that You distribute, alongside
          or as an addendum to the NOTICE text from the Work, provided
          that such additional attribution notices cannot be construed
          as modifying the License.

      You may add Your own copyright statement to Your modifications and
      may provide additional or different license terms and conditions
      for use, reproduction, or distribution of Your modifications, or
      for any such Derivative Works as a whole, provided Your use,
      reproduction, and distribution of the Work otherwise complies with
      the conditions stated in this License.

   5. Submission of Contributions. Unless You explicitly state otherwise,
      any Contribution intentionally submitted for inclusion in the Work
      by You to the Licensor shall be under the terms and conditions of
      this License, without any additional terms or conditions.
      Notwithstanding the above, nothing herein shall supersede or modify
      the terms of any separate license agreement you may have executed
      with Licensor regarding such Contributions.

   6. Trademarks. This License does not grant permission to use the trade
      names, trademarks, service marks, or product names of the Licensor,
      except as required for reasonable and customary use in describing the
      origin of the Work and reproducing the content of the NOTICE file.

   7. Disclaimer of Warranty. Unless required by applicable law or
      agreed to in writing, Licensor provides the Work (and each
      Contributor provides its Contributions) on an "AS IS" BASIS,
      WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or
      implied, including, without limitation, any warranties or conditions
      of TITLE, NON-INFRINGEMENT, MERCHANTABILITY, or FITNESS FOR A
      PARTICULAR PURPOSE. You are solely responsible for determining the
      appropriateness of using or redistributing the Work and assume any
      risks associated with Your exercise of permissions under this License.

   8. Limitation of Liability. In no event and under no legal theory,
      whether in tort (including negligence), contract, or otherwise,
      unless required by applicable law (such as deliberate and grossly
      negligent acts) or agreed to in writing, shall any Contributor be
      liable to You for damages, including any direct, indirect, special,
      incidental, or consequential damages of any character arising as a
      result of this License or out of the use or inability to use the
      Work (including but not limited to damages for loss of goodwill,
      work stoppage, computer failure or malfunction, or any and all
      other commercial damages or losses), even if such Contributor
      has been advised of the possibility of such damages.

   9. Accepting Warranty or Additional Liability. While redistributing
      the Work or Derivative Works thereof, You may choose to offer,
      and charge a fee for, acceptance of support, warranty, indemnity,
      or other liability obligations and/or rights consistent with this
      License. However, in accepting such obligations, You may act only
      on Your own behalf and on Your sole responsibility, not on behalf
      of any other Contributor, and only if You agree to indemnify,
      defend, and hold each Contributor harmless for any liability
      incurred by, or claims asserted against, such Contributor by reason
      of your accepting any such warranty or additional liability.

   END OF TERMS AND CONDITIONS

   APPENDIX: How to apply the Apache License to your work.

      To apply the Apache License to your work, attach the following
      boilerplate notice, with the fields enclosed by brackets "[]"
      replaced with your own identifying information. (Don't include
      the brackets!)  The text should be enclosed in the appropriate
      comment syntax for the file format. We also recommend that a
      file or class name and description of purpose be included on the
      same "printed page" as the copyright notice for easier
      identification within third-party archives.

   Copyright [yyyy] [name of copyright owner]

   Licensed under the Apache License, Version 2.0 (the "License");
   you may not use this file except in compliance with the License.
   You may obtain a copy of the License at

       http://www.apache.org/licenses/LICENSE-2.0

   Unless required by applicable law or agreed to in writing, software
   distributed under the License is distributed on an "AS IS" BASIS,
   WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
   See the License for the specific language governing permissions and
   limitations under the License.
```
