// Tests of the pure formatting helpers of the homed-web BLE plugin.
// Run: node --test test/web/
import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import vm from 'node:vm';

const source = fs.readFileSync(new URL('../../homed-web/plugin/js/ble.js', import.meta.url), 'utf8');
const context = vm.createContext({ DeviceService: class {}, registerPlugin() {} });
vm.runInContext(source + '\nthis.BLEView = BLEView;', context);
const view = context.BLEView;

test('rssi colour levels', () => {
    assert.equal(view.rssiClass(-50), 'success');
    assert.equal(view.rssiClass(-70), 'success');
    assert.equal(view.rssiClass(-71), 'warning');
    assert.equal(view.rssiClass(-85), 'warning');
    assert.equal(view.rssiClass(-86), 'error');
});

test('missing values give null (older ble2homed messages)', () => {
    assert.equal(view.rssi(undefined), null);
    assert.equal(view.rssi(null), null);
    assert.equal(view.source(undefined), null);
    assert.equal(view.source(''), null);
    assert.equal(view.rate(undefined), null);
    assert.equal(view.featureFlags(undefined), null);
    assert.equal(view.featureFlags(0), null);
    assert.equal(view.device({}), null);
    assert.equal(view.sourceType(undefined), null);
});

test('rssi markup', () => {
    assert.equal(view.rssi(-63), '<span class="success">-63</span>');
    assert.equal(view.rssi(-90, true), '<span class="error">-90</span> dBm');
});

test('feature flags', () => {
    assert.deepEqual([...view.featureList(0x21)], ['passive scan', 'raw advertisements']);
    assert.equal(view.featureFlags(0x63), '<span title="passive scan, active connections, raw advertisements, state and mode">0x63</span>');
});

test('source fields', () => {
    assert.equal(view.sourceType('local'), 'adapter');
    assert.equal(view.sourceType('esphome'), 'ESPHome');
    assert.equal(view.sourceKind({ type: 'esphome' }), 'ESPHome');
    assert.equal(view.sourceKind({ type: 'esphome', discovered: true }), 'ESPHome <span class="shade" title="found over mDNS">auto</span>');
    assert.equal(view.sourceKind({ type: 'local' }), 'adapter');
    assert.equal(view.rate(12.345), '12.3');
    assert.equal(view.rate(0), '0.0');
    assert.equal(view.device({ name: 'uzg-01', version: '2025.1.0' }), 'uzg-01 2025.1.0');
});

test('strings from MQTT are escaped', () => {
    assert.equal(view.source('<b>x</b>'), '&lt;b&gt;x&lt;/b&gt;');
    assert.equal(view.escape('a "b" & \'c\''), 'a &quot;b&quot; &amp; &#39;c&#39;');
});
