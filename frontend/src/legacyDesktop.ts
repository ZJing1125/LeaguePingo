// One lazy entry keeps Wails' runtime and generated calls in the same module
// graph. Loading them independently can split their eager initializers into
// circular chunks. Electron never executes this adapter.
import * as Service from '../bindings/leaguepingo/appservice';
import { Events, Window } from '@wailsio/runtime';
export { Service, Events, Window };
