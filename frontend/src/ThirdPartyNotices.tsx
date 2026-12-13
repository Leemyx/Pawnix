import pieceCopyright from './assets/pieces/COPYRIGHT.txt?raw'
import pieceLicense from './assets/pieces/LICENSE.txt?raw'
import kaneoLicense from './assets/licenses/kaneo-cc-by-4.0.txt?raw'
import kaneoAttribution from './assets/pieces/kaneo/ATTRIBUTION.txt?raw'
import chessLicense from '../node_modules/chess.js/LICENSE?raw'
import chessGoLicense from './assets/licenses/chess-go.txt?raw'

export default function ThirdPartyNotices() {
  return (
    <details className="third-party-notices">
      <summary>Third-party notices</summary>
      <h3>Kaneo pieces</h3>
      <pre>{kaneoAttribution + '\n' + kaneoLicense}</pre>
      <h3>Chessnut pieces</h3>
      <pre>{pieceCopyright + '\n' + pieceLicense}</pre>
      <h3>chess.js</h3>
      <pre>{chessLicense}</pre>
      <h3>Go chess library</h3>
      <pre>{chessGoLicense}</pre>
    </details>
  )
}
