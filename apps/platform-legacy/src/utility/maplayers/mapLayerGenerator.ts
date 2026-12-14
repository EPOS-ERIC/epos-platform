import { MapLayer, EposLeafletComponent, WmsTileLayer, WmtsTileLayer } from 'utility/eposLeaflet/eposLeaflet';
import { ExecutionService } from 'services/execution.service';
import * as GeoJSON from 'geojson/../geojson';
import { DistributionFormatType } from 'api/webApi/data/distributionFormatType';
import { DataConfigurable } from '../configurables/dataConfigurable.abstract';
import { MapLayerStrategy } from './mapLayerStrategy.interface';
import { Configurable } from 'api/webApi/data/configurable.interface';
import { GeoJSONMapLayerFactory } from './geoJSONMapLayerFactory';
import { GeoJSONHelper } from './geoJSONHelper';
import { WMSMapLayerFactory } from './wmsMapLayerFactory';
import { DistributionFormat } from 'api/webApi/data/distributionFormat.interface';
import { SimpleDistributionFormat } from 'api/webApi/data/impl/simpleDistributionFormat';
import { MapLayerFactory } from './mapLayerFactory.interface';
import { MapLayerFromConfigurableStrategy } from './mapLayerFromConfigurableStrategy';
import { CompositeMapLayerFactory } from './compositeMapLayerFactory';
import { GeoJSONImageOverlayMapLayerFactory } from './geoJSONImageOverlayMapLayerFactory';
import { Injector } from '@angular/core';
import { CovJSONMapLayerFactory } from './covJSONMapLayerFactory';
import { WMTSMapLayerFactory } from './wmtsMapLayerFactory';
import { Feature } from 'geojson';
import L from 'leaflet';
import { DataSearchConfigurablesServiceResource } from 'pages/dataPortal/modules/dataPanel/services/dataSearchConfigurables.service';
import { DataSearchConfigurablesServiceRegistry } from 'pages/dataPortal/modules/registryPanel/services/dataSearchConfigurables.service';
import { DataConfigurableDataSearch } from 'utility/configurablesDataSearch/dataConfigurableDataSearch';
import { CONTEXT_FACILITY, CONTEXT_RESOURCE } from 'api/api.service.factory';

/** The `MapLayerGenerator` class is responsible for generating map layers based on configurable data
and map configurations. */
export class MapLayerGenerator {
  private readonly executionService: ExecutionService;
  private readonly dataSearchConfigurablesServiceResource: DataSearchConfigurablesServiceResource;
  private readonly dataSearchConfigurablesServiceRegistry: DataSearchConfigurablesServiceRegistry;

  private constructor(
    injector: Injector,
    private readonly fromConfigurable: MapLayerStrategy<Configurable>, //
    private readonly factoryMap: Map<string, MapLayerFactory<unknown, MapLayer>>
  ) {
    this.executionService = injector.get<ExecutionService>(ExecutionService);
    this.dataSearchConfigurablesServiceResource = injector.get<DataSearchConfigurablesServiceResource>(DataSearchConfigurablesServiceResource);
    this.dataSearchConfigurablesServiceRegistry = injector.get<DataSearchConfigurablesServiceRegistry>(DataSearchConfigurablesServiceRegistry);
  }

  /**
   * The function creates a MapLayerGenerator object with various MapLayerFactory objects based on
   * different distribution format types.
   * @param {Injector} injector - The `injector` parameter is an instance of the `Injector` class. It
   * is used for dependency injection, which allows you to provide instances of classes or values to be
   * used by other classes.
   * @returns an instance of the `MapLayerGenerator` class.
   */
  public static make(
    injector: Injector,
  ): MapLayerGenerator {
    const fromConfigurable: MapLayerStrategy<Configurable> = MapLayerFromConfigurableStrategy.make();

    const factoryMap = new Map<string, MapLayerFactory<unknown, MapLayer>>();
    const geoJSONCompositeFactory = new CompositeMapLayerFactory<GeoJSON.GeoJsonObject, MapLayer>([
      new GeoJSONMapLayerFactory(injector),
      new GeoJSONImageOverlayMapLayerFactory(injector),
    ]);

    const covJSONCompositeFactory = new CompositeMapLayerFactory<GeoJSON.GeoJsonObject, MapLayer>([
      new CovJSONMapLayerFactory(injector),
    ]);

    factoryMap.set(DistributionFormatType.APP_GEOJSON, geoJSONCompositeFactory);
    factoryMap.set(DistributionFormatType.APP_JSON, geoJSONCompositeFactory);
    factoryMap.set(DistributionFormatType.APP_EPOS_GEOJSON, geoJSONCompositeFactory);
    factoryMap.set(DistributionFormatType.APP_EPOS_MAP_GEOJSON, geoJSONCompositeFactory);
    factoryMap.set(DistributionFormatType.APP_OGC_WMS, new WMSMapLayerFactory(injector));
    factoryMap.set(DistributionFormatType.APP_OGC_WMTS, new WMTSMapLayerFactory(injector));
    factoryMap.set(DistributionFormatType.APP_COV_JSON, covJSONCompositeFactory);
    factoryMap.set(DistributionFormatType.APP_EPOS_COV_JSON, covJSONCompositeFactory);

    return new MapLayerGenerator(injector, fromConfigurable, factoryMap);
  }

  /**
   * The function creates map layers based on a configurable data source and map configuration.
   * @param {DataConfigurable} dataConfigurable - The `dataConfigurable` parameter is an object of type
   * `DataConfigurable`. It contains the configuration details for the data that will be used to create
   * map layers.
   * @param {EposLeafletComponent} mapConfig - The `mapConfig` parameter is of type
   * `EposLeafletComponent`. It is an object that contains the configuration settings for the map
   * component.
   * @returns An array of MapLayer objects.
   */
  public createMapLayersFromConfigurable(
    dataConfigurable: DataConfigurable,
    mapConfig: EposLeafletComponent,
  ): Array<MapLayer> {
    const dist = dataConfigurable.getDistributionDetails();
    const formats = dist.getMappableFormats();
    const allLayers = new Array<MapLayer>();

    // Track which factories have already been used to avoid duplicate layers
    // (e.g. APP_GEOJSON and APP_EPOS_GEOJSON share the same factory)
    const processedFactories = new Set<MapLayerFactory<unknown, MapLayer>>();

    for (const format of formats) {
      const formatString: string = format.getFormat().toLowerCase();
      const factory = this.factoryMap.get(formatString);

      if (null == factory || processedFactories.has(factory)) {
        continue;
      }
      processedFactories.add(factory);

      // Switch on format
      switch (true) {
        case (DistributionFormatType.in(formatString, [
          DistributionFormatType.APP_JSON,
          DistributionFormatType.APP_GEOJSON,
          DistributionFormatType.APP_EPOS_GEOJSON,
          DistributionFormatType.APP_EPOS_MAP_GEOJSON,
          DistributionFormatType.APP_COV_JSON,
          DistributionFormatType.APP_EPOS_COV_JSON,
        ])):
          allLayers.push(...this.createGeoJSONLayers(dataConfigurable, mapConfig, factory, format));
          break;
        case (DistributionFormatType.is(formatString, DistributionFormatType.APP_OGC_WMS)): {
          const wmsLayers = this.fromConfigurable.createMapLayersFrom(
            dataConfigurable,
            mapConfig,
            factory,
            () => Promise.resolve(format.resourceAccess?.capabilitiesUrl ?? this.executionService.getExecuteUrl(format)),
          );
          wmsLayers.forEach(layer => {
            if (layer instanceof WmsTileLayer && dataConfigurable instanceof DataConfigurableDataSearch) {
              if (format.resourceAccess?.type === 'WMS') {
                layer.options.set('customLayerOptionCapabilitiesUrl', format.resourceAccess.capabilitiesUrl);
                const selection = SimpleDistributionFormat.getWmsSelection(format, dataConfigurable.currentParamValues);
                layer.options.set('layers', selection.layerName);
                layer.options.set('styles', selection.style);
                const transparency = format.resourceAccess.transparencyEditable
                  ? dataConfigurable.currentParamValues.find(parameter => parameter.name === 'customLayerOptionTransparency')?.value
                  : undefined;
                layer.options.set('transparent', transparency == null ? format.resourceAccess.defaultTransparency ?? true : transparency === 'true');
                layer.options.set('customLayerOptionTileParameters', SimpleDistributionFormat.getOperationParameters(format, dataConfigurable.currentParamValues, 'tile'));
                layer.options.set('customLayerOptionFeatureInfoParameters', SimpleDistributionFormat.getOperationParameters(format, dataConfigurable.currentParamValues, 'featureInfo'));
              } else {
                layer.setServiceUrlRetriever(() => dataConfigurable.getOriginatorUrl());
              }
            }
          });
          allLayers.push(...wmsLayers);
          break;
        }
        case (DistributionFormatType.is(formatString, DistributionFormatType.APP_OGC_WMTS)): {
          const wmtsLayers = this.fromConfigurable.createMapLayersFrom(
            dataConfigurable,
            mapConfig,
            factory,
            () => Promise.resolve(format.resourceAccess?.capabilitiesUrl ?? this.executionService.getExecuteUrl(format)),
          );
          wmtsLayers.forEach(layer => {
            if (layer instanceof WmtsTileLayer && dataConfigurable instanceof DataConfigurableDataSearch) {
              if (format.resourceAccess?.type === 'WMTS') {
                layer.options.set('customLayerOptionCapabilitiesUrl', format.resourceAccess.capabilitiesUrl);
                layer.options.set('LAYER', format.resourceAccess.defaultLayer);
                layer.options.set('customLayerOptionServiceLayers', format.resourceAccess.layers);
                layer.options.set('customLayerOptionTileParameters', SimpleDistributionFormat.getOperationParameters(format, dataConfigurable.currentParamValues, 'tile'));
                layer.options.set('customLayerOptionFeatureInfoParameters', SimpleDistributionFormat.getOperationParameters(format, dataConfigurable.currentParamValues, 'featureInfo'));
                if (format.resourceAccess.defaultStyle != null) {
                  layer.options.set('STYLE', format.resourceAccess.defaultStyle);
                }
              } else {
                layer.setServiceUrlRetriever(() => dataConfigurable.getOriginatorUrl());
              }
            }
          });
          allLayers.push(...wmtsLayers);
          break;
        }
      }
    }

    return allLayers;
  }

  public retrieveBoundsFromPlainFeatureCollection(features: Feature[]): number[] {

    const bounds = L.geoJSON(features).getBounds();

    const north = bounds.getNorth();
    const east = bounds.getEast();
    const south = bounds.getSouth();
    const west = bounds.getWest();

    const calculatedBounds = [north, east, south, west];

    return calculatedBounds;
  }


  public retrieveBoundsFromEposImageOverlay(features: Feature[]) {

    const bboxArray: number[][] = [];

    features.forEach(feature => {
      // For image overlays we are receiving bbox in this order:
      // 1. North
      // 2. West
      // 3. South
      // 4. East
      // in the 'calcMinMaxImgOverlay' they are returned in the right order (the order needed for the boundingBox creation and therefore matched also by 'retrieveBoundsFromPlainFeat...()')

      // eslint-disable-next-line @typescript-eslint/no-unsafe-assignment, @typescript-eslint/no-unsafe-member-access
      const featureBboxValues = feature['@epos_image_overlay'].bbox;

      // eslint-disable-next-line @typescript-eslint/no-unsafe-argument
      bboxArray.push(featureBboxValues);

    });

    const bounds: number[] = this.calcMinMaxImgOverlayBounds(bboxArray);

    return bounds;
  }

  public calcMinMaxImgOverlayBounds(array: number[][]): number[] {
    let maxLat: number = -Infinity;
    let minLong: number = Infinity;
    let minLat: number = Infinity;
    let maxLong: number = -Infinity;
    array.forEach(bbox => {
      // North
      if (bbox[0] > maxLat!) {
        // eslint-disable-next-line @typescript-eslint/no-unsafe-assignment
        maxLat = bbox[0];
      }

      // West
      if (bbox[1] < minLong!) {
        // eslint-disable-next-line @typescript-eslint/no-unsafe-assignment
        minLong = bbox[1];
      }

      // South
      if (bbox[2] < minLat!) {
        // eslint-disable-next-line @typescript-eslint/no-unsafe-assignment
        minLat = bbox[2];
      }

      // East
      if (bbox[3] > maxLong!) {
        // eslint-disable-next-line @typescript-eslint/no-unsafe-assignment
        maxLong = bbox[3];
      }
    });

    // reordered
    const north = maxLat;
    const east = maxLong;
    const south = minLat;
    const west = minLong;

    const bounds = [north, east, south, west];

    return bounds;

  }


  private createGeoJSONLayers(
    dataConfigurable: DataConfigurable, //
    mapConfig: EposLeafletComponent, factory: MapLayerFactory<unknown, MapLayer>, //
    format: DistributionFormat,
  ): Array<MapLayer> {
    return this.fromConfigurable.createMapLayersFrom(
      dataConfigurable,
      mapConfig,
      factory,
      this.makeTheDataFunctionForGeoJSON(dataConfigurable, format),
    );
  }

  private makeTheDataFunctionForGeoJSON(
    dataConfigurable: DataConfigurable,
    format: DistributionFormat,
  ): () => Promise<GeoJSON.GeoJsonObject> {
    let returnPromise: Promise<GeoJSON.GeoJsonObject>;
    return () => {
      if (null == returnPromise) {
        returnPromise = this.executionService.executeDistributionFormat(
          dataConfigurable.getDistributionDetails(),
          format,
          dataConfigurable.getParameterDefinitions(),
          dataConfigurable.currentParamValues.slice(),
        ).then(data => {
          if (format.getFormat().toLowerCase() === DistributionFormatType.APP_JSON && !GeoJSONHelper.isFeatureCollection(data)) {
            throw new Error('The JSON response is not a GeoJSON FeatureCollection.');
          }
          return data as GeoJSON.GeoJsonObject;
        });
        // if type is FeatureCollection, data as FeatureCollection and pass it to mapIntService
        returnPromise.then((data) => {

          if (data.type === 'FeatureCollection') {

            const asFeatureCollection = data as GeoJSON.FeatureCollection;
            const features = asFeatureCollection.features;

            let bounds: Array<number> = [];

            if (features.length === 0) {
              return;
            }

            if ('@epos_image_overlay' in features[0]) {
              bounds = this.retrieveBoundsFromEposImageOverlay(features);
            }
            else {
              bounds = this.retrieveBoundsFromPlainFeatureCollection(features);
            }

            this.updateLayerBbox(dataConfigurable, bounds);

          }
          // if type 'Coverage'
          else if ('ranges' in data) {
            // eslint-disable-next-line @typescript-eslint/no-explicit-any
            const asRecord = data as Record<string, any>;
            if (asRecord.type != null && asRecord.type === 'Coverage') {
              try {
                // eslint-disable-next-line @typescript-eslint/no-unsafe-assignment, @typescript-eslint/no-unsafe-member-access
                const north = asRecord.domain.axes.y.values[0];
                // eslint-disable-next-line @typescript-eslint/no-unsafe-assignment, @typescript-eslint/no-unsafe-member-access
                const east = asRecord.domain.axes.x.values[0];
                // eslint-disable-next-line @typescript-eslint/no-unsafe-assignment, @typescript-eslint/no-unsafe-member-access
                const south = asRecord.domain.axes.y.values[0];
                // eslint-disable-next-line @typescript-eslint/no-unsafe-assignment, @typescript-eslint/no-unsafe-member-access
                const west = asRecord.domain.axes.x.values[0];

                // eslint-disable-next-line @typescript-eslint/no-unsafe-assignment
                const bounds: number[] = [north, east, south, west];

                this.updateLayerBbox(dataConfigurable, bounds);

              }
              catch (e) {
                console.log(e);
              }
            }
          }
          // if type 'CoverageCollection' (CovJSON with multiple coverages)
          else if ((data as unknown as Record<string, unknown>).type === 'CoverageCollection') {
            // eslint-disable-next-line @typescript-eslint/no-explicit-any
            const asCC = data as unknown as Record<string, any>;
            // eslint-disable-next-line @typescript-eslint/no-unsafe-assignment, @typescript-eslint/no-unsafe-member-access
            const coverages: unknown[] = asCC.coverages ?? [];
            const validCoords: Array<number[]> = [];

            coverages.forEach((cov: unknown) => {
              // eslint-disable-next-line @typescript-eslint/no-explicit-any
              const c = cov as Record<string, any>;
              // eslint-disable-next-line @typescript-eslint/no-unsafe-assignment, @typescript-eslint/no-unsafe-member-access
              const yValues = c.domain?.axes?.y?.values;
              // eslint-disable-next-line @typescript-eslint/no-unsafe-assignment, @typescript-eslint/no-unsafe-member-access
              const xValues = c.domain?.axes?.x?.values;
              if (yValues != null && xValues != null) {
                // eslint-disable-next-line @typescript-eslint/no-unsafe-member-access
                const lat = Number(yValues[0]);
                // eslint-disable-next-line @typescript-eslint/no-unsafe-member-access
                const lng = Number(xValues[0]);
                if (lat != null && lng != null) {
                  validCoords.push([lat, lng]);
                }
              }
            });

            if (validCoords.length > 0) {
              try {
                const features = validCoords.map(([lat, lng]) => ({
                  type: 'Feature' as const,
                  geometry: { type: 'Point' as const, coordinates: [lng, lat] },
                  properties: {}
                }));
                const bounds = this.retrieveBoundsFromPlainFeatureCollection(features as GeoJSON.Feature[]);
                this.updateLayerBbox(dataConfigurable, bounds);
              } catch (e) {
                console.log(e);
              }
            }
            // If all coordinates are null (service intentionally omits map position),
            // skip the bbox update gracefully — no log needed.
          }
          else {
            console.log('Type of data is not a FeatureCollection');
          }
        }).catch((error) => {
          // can't retrieve GeoJSON Data, so no data to pass for the bbox
          console.error('No GeoJSONData.', error);
        });
      }
      return returnPromise;
    };
  }

  private updateLayerBbox(dataConfigurable: DataConfigurable, bounds: Array<number>): void {
    if (dataConfigurable.context === CONTEXT_RESOURCE) {
      void this.dataSearchConfigurablesServiceResource.updateLayerBbox(dataConfigurable.id, bounds);
    } else if (dataConfigurable.context === CONTEXT_FACILITY) {
      void this.dataSearchConfigurablesServiceRegistry.updateLayerBbox(dataConfigurable.id, bounds);
    }
  }

}
