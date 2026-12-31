import { viewLabel, type Implementation } from '@/data/projects';
import Policy from '@/components/Policy';
import { GITHUB_URL, SITE_HOST, SITE_URL } from '@/lib/constants';

const sections = [
  {
    id: 'acceptance-of-terms',
    title: 'Acceptance of Terms',
    body: (
      <>
        <p>
          By accessing or using the ETH2030 website (
          <a href={SITE_URL} className="text-eth-purple hover:underline">
            {SITE_HOST}
          </a>
          ), GitHub repository, documentation, or any associated software (collectively, the
          &ldquo;Service&rdquo;), you agree to be bound by these Terms of Service. If you do not agree, do
          not use the Service.
        </p>
      </>
    ),
  },
  {
    id: 'description-of-service',
    title: 'Description of Service',
    body: (
      <>
        <p>
          ETH2030 is an <strong className="text-eth-text">experimental, open-source</strong> Ethereum
          execution client targeting the EF L1 Strawmap roadmap. The project is licensed under LGPL-3.0 /
          GPL-3.0 and is provided for research and educational purposes. ETH2030 is not a commercial product
          and does not offer paid services, API access, or hosted infrastructure.
        </p>
      </>
    ),
  },
  {
    id: 'experimental-software-disclaimer',
    title: 'Experimental Software Disclaimer',
    body: (
      <>
        <div className="notice my-4">
          <p>
            <strong>ETH2030 is experimental research software.</strong> It is not production-ready. It has
            not been formally audited for security. Do not use it to manage real funds, validate mainnet
            blocks, or run production infrastructure. Running this software on mainnet or any network with
            real value is entirely at your own risk.
          </p>
        </div>
      </>
    ),
  },
  {
    id: 'open-source-license',
    title: 'Open-Source License',
    body: (
      <>
        <p>
          The ETH2030 source code is released under the LGPL-3.0 and GPL-3.0 licenses. Your use of the
          source code is governed by those licenses. These Terms of Service govern your use of the website,
          documentation, and any non-code materials provided by the project.
        </p>
      </>
    ),
  },
  {
    id: 'permitted-use',
    title: 'Permitted Use',
    body: (
      <>
        <p>You may use the Service for lawful purposes including:</p>
        <ul className="list-disc list-inside mt-2 space-y-1">
          <li>Reviewing, studying, and learning from the source code</li>
          <li>Running the software on test networks (devnets, testnets)</li>
          <li>Contributing to the project via pull requests</li>
          <li>Forking and modifying the code under the applicable license</li>
          <li>Referencing the project in research or educational materials</li>
        </ul>
      </>
    ),
  },
  {
    id: 'prohibited-uses',
    title: 'Prohibited Uses',
    body: (
      <>
        <p>You agree not to:</p>
        <ul className="list-disc list-inside mt-2 space-y-1">
          <li>Use the software to attack, disrupt, or exploit any blockchain network</li>
          <li>Misrepresent ETH2030 as production-ready or formally audited</li>
          <li>Use the project name or branding to imply endorsement of unrelated products</li>
          <li>Introduce malicious code or vulnerabilities into contributions</li>
          <li>Violate any applicable laws or regulations in your jurisdiction</li>
        </ul>
      </>
    ),
  },
  {
    id: 'no-financial-advice',
    title: 'No Financial Advice',
    body: (
      <>
        <p>
          Nothing on this website or in the ETH2030 documentation constitutes financial, investment, or
          trading advice. The project implements Ethereum protocol specifications for research purposes. Any
          references to tokens, gas, staking, or economic mechanisms are purely technical in nature.
        </p>
      </>
    ),
  },
  {
    id: 'contributions',
    title: 'Contributions',
    body: (
      <>
        <p>
          By submitting a pull request or other contribution to ETH2030, you agree that your contribution is
          licensed under the same LGPL-3.0 / GPL-3.0 license as the project. You represent that you have the
          right to make the contribution and that it does not infringe any third-party rights.
        </p>
      </>
    ),
  },
  {
    id: 'disclaimer-of-warranties',
    title: 'Disclaimer of Warranties',
    body: (
      <>
        <p className="uppercase font-semibold text-eth-text/80">
          The Service is provided &ldquo;as is&rdquo; and &ldquo;as available&rdquo; without warranties of
          any kind, either express or implied, including but not limited to warranties of merchantability,
          fitness for a particular purpose, non-infringement, or availability. We do not warrant that the
          software is free of bugs, errors, vulnerabilities, or interruptions.
        </p>
      </>
    ),
  },
  {
    id: 'limitation-of-liability',
    title: 'Limitation of Liability',
    body: (
      <>
        <p className="uppercase font-semibold text-eth-text/80">
          In no event shall the ETH2030 contributors, maintainers, or affiliates be liable for any indirect,
          incidental, special, consequential, or punitive damages, including but not limited to loss of
          funds, data, profits, or goodwill, arising out of or in connection with your use of or inability
          to use the Service, even if advised of the possibility of such damages.
        </p>
      </>
    ),
  },
  {
    id: 'indemnification',
    title: 'Indemnification',
    body: (
      <>
        <p>
          You agree to indemnify, defend, and hold harmless the ETH2030 contributors and maintainers from
          any claims, damages, losses, or expenses (including reasonable legal fees) arising from your use
          of the Service or your violation of these Terms.
        </p>
      </>
    ),
  },
  {
    id: 'changes-to-terms',
    title: 'Changes to Terms',
    body: (
      <>
        <p>
          We may update these Terms at any time. Changes take effect when posted on this page. Your
          continued use of the Service after changes constitutes acceptance of the updated Terms. We
          encourage you to review this page periodically.
        </p>
      </>
    ),
  },
  {
    id: 'governing-law',
    title: 'Governing Law',
    body: (
      <>
        <p>
          These Terms shall be governed by and construed in accordance with applicable law, without regard
          to conflict of law principles.
        </p>
      </>
    ),
  },
  {
    id: 'contact',
    title: 'Contact',
    body: (
      <>
        <p>
          For questions about these Terms, open an issue on our{' '}
          <a
            href={`${GITHUB_URL}/issues`}
            target="_blank"
            rel="noopener noreferrer"
            className="text-eth-purple hover:underline"
          >
            GitHub repository
          </a>
          .
        </p>
      </>
    ),
  },
];

export default function TermsPage({ view }: { view: Implementation }) {
  return (
    <Policy
      title="Terms of Service"
      notice={view !== 'go' && (<div className="mb-6">
        {view === 'cpp' && (
          <p>The software licenses below apply to the Go project. See the <a href="/cpp/#repositories">C++ repositories</a> for each client’s terms.</p>
        )}
        {view === 'blood' && <p>These website terms describe the original Go project. Each Blood client publishes its own software license.</p>}
        {view !== 'cpp' && (
          <>Looking for the license of a {viewLabel[view]} project? <a href={`/${view}/#repositories`}>Check each repository’s license</a>.</>
        )}
      </div>)}
      updated="November 12, 2026"
      sections={sections}
      related={{ href: '/privacy/', title: 'Privacy Policy' }}
    />
  );
}
